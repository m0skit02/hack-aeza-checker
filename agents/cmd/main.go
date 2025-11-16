package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/text/encoding/charmap"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type AgentConfig struct {
	ID                string
	Token             string
	APIURL            string
	Name              string
	Location          string
	HeartbeatInterval time.Duration
	TaskPollInterval  time.Duration
	RedisClient       *redis.Client
}

type Task struct {
	ID      string   `json:"id"`
	Target  string   `json:"target"`
	Checks  []string `json:"checks"`
	AgentID string   `json:"agent_id"`
}

func main() {
	_ = godotenv.Load("./agents/.env")
	cfg := loadConfig()

	fmt.Printf("🚀 Starting agent '%s' (%s)\n", cfg.Name, cfg.ID)
	fmt.Printf("📡 API: %s\n", cfg.APIURL)
	fmt.Printf("💾 Redis: %s\n", os.Getenv("REDIS_HOST"))
	fmt.Printf("⏱ Heartbeat every %v sec, polling tasks every %v sec\n\n",
		cfg.HeartbeatInterval.Seconds(), cfg.TaskPollInterval.Seconds())

	waitForAPI(cfg)
	waitForRedis(cfg)

	go heartbeatLoop(cfg)
	taskLoop(cfg)
}

// ===============================
// CONFIG
// ===============================
func loadConfig() AgentConfig {
	interval, _ := strconv.Atoi(getEnv("HEARTBEAT_INTERVAL", "15"))
	taskPoll, _ := strconv.Atoi(getEnv("TASK_POLL_INTERVAL", "5"))

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", getEnv("REDIS_HOST", "localhost"), getEnv("REDIS_PORT", "6379")),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       mustInt(getEnv("REDIS_DB", "0")),
	})

	return AgentConfig{
		ID:                os.Getenv("AGENT_ID"),
		Token:             os.Getenv("AGENT_TOKEN"),
		APIURL:            os.Getenv("API_URL"),
		Name:              os.Getenv("AGENT_NAME"),
		Location:          os.Getenv("AGENT_LOCATION"),
		HeartbeatInterval: time.Duration(interval) * time.Second,
		TaskPollInterval:  time.Duration(taskPoll) * time.Second,
		RedisClient:       rdb,
	}
}

// ===============================
// WAIT FOR SERVICES
// ===============================
func waitForAPI(cfg AgentConfig) {
	for {
		fmt.Printf("cfg: %+v\n", cfg)
		resp, err := http.Get(cfg.APIURL + "/api/metrics") // простой ping к API
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			fmt.Println("✅ API ready")
			return
		}
		fmt.Println("⏳ Waiting for API...")
		time.Sleep(3 * time.Second)
	}
}

func waitForRedis(cfg AgentConfig) {
	ctx := context.Background()
	for {
		_, err := cfg.RedisClient.Ping(ctx).Result()
		if err == nil {
			fmt.Println("✅ Redis ready")
			return
		}
		fmt.Println("⏳ Waiting for Redis...")
		time.Sleep(3 * time.Second)
	}
}

// ===============================
// HEARTBEAT LOOP
// ===============================
func heartbeatLoop(cfg AgentConfig) {
	for {
		// 1) отправляем heartbeat
		if err := sendHeartbeat(cfg); err != nil {
			logrus.Errorf("❌ heartbeat send failed: %v", err)
		} else {
			logrus.Debug("💓 heartbeat sent")
		}

		// 2) обновляем статус агента
		if err := setStatus(cfg, "active"); err != nil {
			logrus.Errorf("⚠️ failed to update agent status: %v", err)
		} else {
			logrus.Debug("✅ status updated")
		}

		// 3) ждём следующий цикл
		time.Sleep(cfg.HeartbeatInterval)
	}
}

// ===============================
// TASK LOOP
// ===============================
func taskLoop(cfg AgentConfig) {
	ctx := context.Background()

	for {
		// Ожидание задачи из Redis
		result, err := cfg.RedisClient.BLPop(ctx, 0*time.Second, "task_queue").Result()
		if err != nil {
			fmt.Println("❌ Redis error:", err)
			time.Sleep(5 * time.Second)
			continue
		}

		if len(result) < 2 {
			continue
		}

		var task Task
		if err := json.Unmarshal([]byte(result[1]), &task); err != nil {
			fmt.Println("⚠️ Invalid task JSON:", err)
			continue
		}

		fmt.Printf("🧩 Received task: %s (%v checks)\n", task.Target, task.Checks)

		executeTask(task)
	}
}

// ===============================
// TASK EXECUTION
// ===============================
func executeTask(task Task) {
	fmt.Printf("🧩 Executing task: %s (%v checks)\n", task.Target, task.Checks)

	results := make(map[string]interface{}) // собираем все результаты

	for _, check := range task.Checks {
		target := task.Target
		start := time.Now()
		result := make(map[string]interface{})
		result["check"] = check
		result["started_at"] = time.Now().Format(time.RFC3339)

		switch check {
		case "ping":
			cmd := exec.Command("ping", "-n", "1", task.Target)
			out, err := cmd.CombinedOutput()
			decoder := charmap.CodePage866.NewDecoder()
			decoded, err := decoder.Bytes(out)
			if err != nil {
				result["decode_error"] = err.Error()
			}
			result["output"] = string(decoded)
			result["duration_ms"] = time.Since(start).Milliseconds()
			if err != nil {
				result["status"] = "fail"
				result["error"] = err.Error()
				fmt.Printf("❌ ping %s failed: %v\n", task.Target, err)
			} else {
				result["status"] = "ok"
				fmt.Printf("✅ ping %s OK (%v)\n", task.Target, time.Since(start))
			}

		case "tcp":
			if !strings.Contains(target, ":") {
				target += ":80"
			}
			conn, err := net.DialTimeout("tcp", target, 3*time.Second)
			result["duration_ms"] = time.Since(start).Milliseconds()
			if err != nil {
				result["status"] = "fail"
				result["error"] = err.Error()
				fmt.Printf("❌ tcp %s failed: %v\n", target, err)
			} else {
				conn.Close()
				result["status"] = "ok"
				fmt.Printf("✅ tcp %s OK (%v)\n", target, time.Since(start))
			}

		case "http":
			resp, err := http.Get("http://" + task.Target)
			result["duration_ms"] = time.Since(start).Milliseconds()
			if err != nil {
				result["status"] = "fail"
				result["error"] = err.Error()
				fmt.Printf("❌ http %s failed: %v\n", task.Target, err)
			} else {
				defer resp.Body.Close()
				result["status"] = "ok"
				result["http_status"] = resp.StatusCode
				fmt.Printf("✅ http %s OK (%v, status: %d)\n", task.Target, time.Since(start), resp.StatusCode)
			}

		case "https":
			resp, err := http.Get("https://" + task.Target)
			result["duration_ms"] = time.Since(start).Milliseconds()
			if err != nil {
				result["status"] = "fail"
				result["error"] = err.Error()
				fmt.Printf("❌ https %s failed: %v\n", task.Target, err)
			} else {
				defer resp.Body.Close()
				result["status"] = "ok"
				result["http_status"] = resp.StatusCode
				fmt.Printf("✅ https %s OK (%v, status: %d)\n", task.Target, time.Since(start), resp.StatusCode)
			}

		case "dns_a", "dns_ns", "dns_txt", "dns_mx", "dns_aaaa":
			result["status"], result["data"] = handleDNSResult(task.Target, check)
			result["duration_ms"] = time.Since(start).Milliseconds()

		case "traceroute":
			cmd := exec.Command("tracert", "-d", "-h", "5", task.Target)
			out, err := cmd.CombinedOutput()
			decoder := charmap.CodePage866.NewDecoder()
			decoded, err := decoder.Bytes(out)
			if err != nil {
				result["decode_error"] = err.Error()
			}
			result["output"] = string(decoded)
			result["duration_ms"] = time.Since(start).Milliseconds()
			if err != nil {
				result["status"] = "fail"
				result["error"] = err.Error()
				fmt.Printf("❌ traceroute %s failed: %v\n", task.Target, err)
			} else {
				result["status"] = "ok"
				fmt.Printf("✅ traceroute %s OK (%v)\n", task.Target, time.Since(start))
			}

		default:
			result["status"] = "unknown"
			result["error"] = "unsupported check type"
			fmt.Printf("⚠️ Unknown check type: %s\n", check)
		}

		results[check] = result
	}

	// Отправляем все результаты на сервер
	sendResultToAPI(task, results)
}

func sendResultToAPI(task Task, resultData map[string]interface{}) {
	apiURL := getEnv("API_URL", "http://localhost:8081")

	// Сериализуем resultData в JSON-строку
	resultJSON, err := json.Marshal(resultData)
	if err != nil {
		fmt.Printf("❌ Failed to encode result data: %v\n", err)
		return
	}

	payload := map[string]interface{}{
		"task_id":      task.ID,
		"agent_id":     task.AgentID,
		"result_data":  string(resultJSON), // 🔥 строка, а не объект
		"completed_at": time.Now().Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("❌ Failed to encode payload: %v\n", err)
		return
	}

	resp, err := http.Post(apiURL+"/api/results", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("❌ Failed to send result to API: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		fmt.Printf("⚠️ Unexpected response from API: %s\n", resp.Status)
	} else {
		fmt.Println("📨 Result successfully sent to API ✅")
	}
}

func handleDNSResult(target, check string) (string, interface{}) {
	switch check {
	case "dns_a":
		ips, err := net.LookupHost(target)
		if err != nil {
			return "fail", err.Error()
		}
		return "ok", ips
	case "dns_ns":
		ns, _ := net.LookupNS(target)
		list := []string{}
		for _, n := range ns {
			list = append(list, n.Host)
		}
		return "ok", list
	case "dns_txt":
		txt, _ := net.LookupTXT(target)
		return "ok", txt
	case "dns_mx":
		mx, _ := net.LookupMX(target)
		list := []map[string]interface{}{}
		for _, m := range mx {
			list = append(list, map[string]interface{}{"host": m.Host, "pref": m.Pref})
		}
		return "ok", list
	case "dns_aaaa":
		ips, _ := net.LookupIP(target)
		list := []string{}
		for _, ip := range ips {
			if ip.To4() == nil {
				list = append(list, ip.String())
			}
		}
		return "ok", list
	default:
		return "fail", "unsupported"
	}
}

func handleDNS(target, check string) {
	switch check {
	case "dns_a":
		ips, _ := net.LookupHost(target)
		fmt.Println("📦 A records:", ips)
	case "dns_ns":
		ns, _ := net.LookupNS(target)
		for _, n := range ns {
			fmt.Println("📦 NS:", n.Host)
		}
	case "dns_txt":
		txt, _ := net.LookupTXT(target)
		fmt.Println("📦 TXT:", txt)
	case "dns_mx":
		mx, _ := net.LookupMX(target)
		for _, m := range mx {
			fmt.Printf("📦 MX: %s (pref: %d)\n", m.Host, m.Pref)
		}
	}
}

func pingTarget(target string) {
	start := time.Now()
	conn, err := net.DialTimeout("ip4:icmp", target, 2*time.Second)
	if err != nil {
		fmt.Printf("❌ ping %s failed: %v\n", target, err)
		return
	}
	_ = conn.Close()
	fmt.Printf("✅ ping %s OK (%v)\n", target, time.Since(start))
}

func tcpCheck(target string) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", target, 3*time.Second)
	if err != nil {
		fmt.Printf("❌ tcp %s failed: %v\n", target, err)
		return
	}
	_ = conn.Close()
	fmt.Printf("✅ tcp %s OK (%v)\n", target, time.Since(start))
}

func httpCheck(target string) {
	start := time.Now()
	resp, err := http.Get(target)
	if err != nil {
		fmt.Printf("❌ http %s failed: %v\n", target, err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("✅ http %s %d (%v)\n", target, resp.StatusCode, time.Since(start))
}

// ===============================
// HELPERS
// ===============================
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

// ===============================
// API HELPERS
// ===============================
func sendHeartbeat(cfg AgentConfig) error {
	url := fmt.Sprintf("%s/api/agents/%s/heartbeat", cfg.APIURL, cfg.ID)

	req, err := http.NewRequest(http.MethodPut, url, nil)
	if err != nil {
		return fmt.Errorf("create heartbeat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("do heartbeat request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("heartbeat unexpected status: %s", resp.Status)
	}
	return nil
}

// setStatus отправляет PUT /api/agents/:id/status с телом {"status": "..."} и возвращает ошибку
func setStatus(cfg AgentConfig, status string) error {
	url := fmt.Sprintf("%s/api/agents/%s/status", cfg.APIURL, cfg.ID)

	body, err := json.Marshal(map[string]string{"status": status})
	if err != nil {
		return fmt.Errorf("marshal status body: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create status request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("do status request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status update unexpected status: %s", resp.Status)
	}
	return nil
}

-- ===============================
-- MIGRATION: Initial schema (v4, with daily metrics)
-- ===============================

-- Включаем расширения для UUID
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- -------------------------------
-- ENUM-типы для статусов и типов задач
-- -------------------------------
DO $$
BEGIN
        -- ---------- agent_status ----------
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'agent_status') THEN
CREATE TYPE agent_status AS ENUM ('active', 'offline');
END IF;

        -- ---------- task_status ----------
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_status') THEN
CREATE TYPE task_status AS ENUM ('pending', 'in_progress', 'done', 'error');
END IF;

        -- ---------- task_type ----------
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_type') THEN
CREATE TYPE task_type AS ENUM ('ping', 'http', 'tcp', 'dns', 'traceroute');
END IF;

        -- ---------- check_type ----------
        IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'check_type') THEN
ALTER TYPE check_type RENAME TO check_type_old;
END IF;

CREATE TYPE check_type AS ENUM (
            'ping',
            'http',
            'https',
            'tcp',
            'traceroute',
            'dns_a',
            'dns_aaaa',
            'dns_mx',
            'dns_ns',
            'dns_txt'
            );

IF EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_name = 'tasks' AND column_name = 'checks'
        ) THEN
ALTER TABLE tasks
ALTER COLUMN checks TYPE check_type[]
                    USING checks::text::check_type[];
END IF;

DROP TYPE IF EXISTS check_type_old;
END$$;

-- -------------------------------
-- Таблица: agents
-- -------------------------------
CREATE TABLE IF NOT EXISTS agents (
                                      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    token TEXT UNIQUE NOT NULL,
    last_heartbeat TIMESTAMP WITH TIME ZONE,
    status agent_status NOT NULL DEFAULT 'offline',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

-- -------------------------------
-- Таблица: tasks
-- -------------------------------
CREATE TABLE IF NOT EXISTS tasks (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target TEXT NOT NULL,
    checks check_type[] NOT NULL,
    type task_type DEFAULT 'ping',
    agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    status task_status DEFAULT 'pending',
    requested_by TEXT DEFAULT 'system',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

-- -------------------------------
-- Таблица: results
-- -------------------------------
CREATE TABLE IF NOT EXISTS results (
                                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID REFERENCES tasks(id) ON DELETE CASCADE,
    agent_id UUID REFERENCES agents(id) ON DELETE CASCADE,
    target TEXT,
    result_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    completed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

-- -------------------------------
-- Таблица: metrics_daily
-- -------------------------------
CREATE TABLE IF NOT EXISTS daily_metrics (
                                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    date DATE UNIQUE NOT NULL,
    checks_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

-- Триггер для автообновления updated_at
CREATE OR REPLACE FUNCTION update_metrics_timestamp()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
        IF NOT EXISTS (
            SELECT 1 FROM pg_trigger WHERE tgname = 'trigger_update_metrics_timestamp'
        ) THEN
CREATE TRIGGER trigger_update_metrics_timestamp
    BEFORE UPDATE ON metrics_daily
    FOR EACH ROW
    EXECUTE FUNCTION update_metrics_timestamp();
END IF;
    END$$;

-- -------------------------------
-- Индексы для ускорения поиска
-- -------------------------------
CREATE INDEX IF NOT EXISTS idx_agents_status ON agents(status);
CREATE INDEX IF NOT EXISTS idx_agents_last_heartbeat ON agents(last_heartbeat);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_type ON tasks(type);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);

CREATE INDEX IF NOT EXISTS idx_results_task_id ON results(task_id);
CREATE INDEX IF NOT EXISTS idx_results_agent_id ON results(agent_id);
CREATE INDEX IF NOT EXISTS idx_results_completed_at ON results(completed_at);

CREATE INDEX IF NOT EXISTS idx_metrics_daily_date ON metrics_daily(date);

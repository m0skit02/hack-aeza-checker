import React, { useEffect, useState, useRef } from "react";

export default function ResultsFeed() {
  const [results, setResults] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const containerRef = useRef(null);
  const scrollTopRef = useRef(0);

  const fetchResults = async () => {
    setLoading(true);
    setError(null);

    try {
      const res = await fetch("http://localhost:8080/api/results/");
      if (!res.ok) throw new Error(`Ошибка ${res.status}`);
      const data = await res.json();

      // сохраняем текущее положение скролла
      if (containerRef.current) {
        scrollTopRef.current = containerRef.current.scrollTop;
      }

      setResults(data.data || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchResults();
    const interval = setInterval(fetchResults, 5000);
    return () => clearInterval(interval);
  }, []);

  // восстанавливаем скролл после обновления результатов
  useEffect(() => {
    if (containerRef.current) {
      containerRef.current.scrollTop = scrollTopRef.current;
    }
  }, [results]);

  if (loading && results.length === 0) return <p>Загрузка результатов...</p>;
  if (error) return <p className="text-red-600">Ошибка: {error}</p>;
  if (!loading && results.length === 0) return <p>Нет результатов</p>;

  return (
    <div
      ref={containerRef}
      className="space-y-2 max-h-[600px] overflow-auto border p-2 rounded"
    >
      {results.map((res) => (
        <div key={res.id} className="border p-2 rounded bg-gray-50">
          <div>
            <h1>
              <strong>Completed at: </strong>
              {new Date(res.completed_at).toLocaleString()}
            </h1>
            <h2>
              <strong>Task:</strong>
            </h2>
            <div className="pl-5">
              <p>
                <strong>id: </strong>
                {res.task_id}
              </p>
              <p>
                <strong>status: </strong>
                {res.task.status}
              </p>
              <p>
                <strong>target: </strong>
                {res.task.target}
              </p>
              <p>
                <strong>checks: </strong>
                {res.task.checks.join(", ")}
              </p>
              <p>
                <strong>created_at: </strong>
                {new Date(res.task.created_at).toLocaleString()}
              </p>
            </div>
          </div>
          <div>
            <h1>
              <strong>Agent:</strong>
            </h1>
            <div className="pl-5">
              <p>
                <strong>id: </strong>
                {res.agent_id}
              </p>
              <p>
                <strong>name: </strong>
                {res.agent.name}
              </p>
              <p>
                <strong>status: </strong>
                {res.agent.status}
              </p>
              <p>
                <strong>last heartbeat: </strong>
                {new Date(res.agent.last_heartbeat).toLocaleString()}
              </p>
            </div>
          </div>
          <div>
            <h1>
              <strong>Results:</strong>
            </h1>
            <div className="pl-5">
              {res.result_data &&
                Object.entries(JSON.parse(res.result_data)).map(
                  ([checkName, checkData]) => (
                    <div
                      key={checkName}
                      className="border p-2 rounded bg-white mb-3"
                    >
                      <h1>
                        <strong>check type: </strong>
                        {checkName}
                      </h1>
                      <h1>
                        <strong>status: </strong>
                        {checkData.status}
                      </h1>
                      <h1>
                        <strong>duration: </strong>
                        {checkData.duration_ms} ms
                      </h1>
                      <h1>
                        <strong>result: </strong>
                        {checkData.data && Array.isArray(checkData.data) && (
                          <ul className="list-disc pl-5 mt-1">
                            {checkData.data.map((item, idx) => (
                              <li key={idx} className="break-words">
                                {item}
                              </li>
                            ))}
                          </ul>
                        )}
                      </h1>
                    </div>
                  )
                )}
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
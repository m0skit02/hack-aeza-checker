import React, { useState } from "react";

export default function CheckForm() {
  const [target, setTarget] = useState("");
  const [checks, setChecks] = useState([]);
  const [agentId, setAgentId] = useState("");
  const [response, setResponse] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const availableChecks = ["http", "ping", "tcp", "traceroute", "dns_a", "dns_txt"];

  const handleCheckToggle = (check) => {
    setChecks((prev) =>
      prev.includes(check) ? prev.filter((c) => c !== check) : [...prev, check]
    );
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setResponse(null);

    try {
      const res = await fetch("http://localhost:8080/api/tasks/", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          target,
          checks,
          agent_id: agentId,
        }),
      });

      if (!res.ok) throw new Error(`Ошибка ${res.status}`);
      const data = await res.json();
      setResponse(data);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div>
        <label className="block text-sm font-medium text-slate-700 mb-1">
          Target
        </label>
        <input
          type="text"
          value={target}
          onChange={(e) => setTarget(e.target.value)}
          placeholder="Например, google.com"
          required
          className="w-full border rounded p-2"
        />
      </div>

      <div>
        <label className="block text-sm font-medium text-slate-700 mb-1">
          Checks
        </label>
        <div className="flex flex-wrap gap-2">
          {availableChecks.map((check) => (
            <label
              key={check}
              className={`flex items-center gap-1 px-2 py-1 rounded border cursor-pointer ${
                checks.includes(check)
                  ? "bg-blue-100 border-blue-400"
                  : "bg-gray-50 border-gray-300"
              }`}
            >
              <input
                type="checkbox"
                checked={checks.includes(check)}
                onChange={() => handleCheckToggle(check)}
              />
              {check}
            </label>
          ))}
        </div>
      </div>

      <div>
        <label className="block text-sm font-medium text-slate-700 mb-1">
          Agent ID
        </label>
        <input
          type="text"
          value={agentId}
          onChange={(e) => setAgentId(e.target.value)}
          placeholder="930ab42d-c9a5-4f4e-97d9-3f95ffe1eb61"
          required
          className="w-full border rounded p-2"
        />
      </div>

      <button
        type="submit"
        disabled={loading}
        className="w-full bg-slate-900 text-white py-2 rounded hover:bg-slate-800"
      >
        {loading ? "Отправка..." : "Отправить запрос"}
      </button>

      {error && <p className="text-red-600 text-sm mt-2">Ошибка: {error}</p>}
      {response && (
        <pre className="bg-gray-100 p-3 rounded text-sm overflow-auto">
          {JSON.stringify(response, null, 2)}
        </pre>
      )}
    </form>
  );
}
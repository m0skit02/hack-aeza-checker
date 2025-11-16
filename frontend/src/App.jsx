import React from "react";
import CheckForm from "./api/components/CheckForm";
import ResultsFeed from "./api/components/ResultsFeed";

export default function App() {
  return (
    <div className="min-h-screen bg-gray-50 text-slate-800 p-6">
      <header className="max-w-4xl mx-auto flex items-center gap-4 mb-6">
        <div className="w-12 h-12 rounded-full bg-slate-900 flex items-center justify-center text-white font-bold">
          PS
        </div>
        <div>
          <h1 className="text-2xl font-semibold">
            Posusekam — Network Checker
          </h1>
          <p className="text-sm text-slate-600">
            Check HTTP, ping, TCP, traceroute and DNS from distributed agents.
          </p>
        </div>
      </header>

      <main className="max-w-4xl mx-auto grid grid-cols-1 md:grid-cols-3 gap-6">
        <section className="md:col-span-1 bg-white p-4 rounded-lg shadow-sm">
          <CheckForm />
        </section>

        <section className="md:col-span-2 bg-white p-4 rounded-lg shadow-sm">
          <ResultsFeed />
        </section>
      </main>
    </div>
  );
}
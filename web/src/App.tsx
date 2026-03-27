import { Link, Routes, Route } from "react-router-dom";
import { Dashboard } from "./pages/Dashboard";
import { Nodes } from "./pages/Nodes";
import { Workloads } from "./pages/Workloads";
import { Events } from "./pages/Events";

export default function App() {
  return (
    <div className="min-h-screen bg-slate-50">
      <header className="bg-white border-b border-slate-200 px-6 py-3">
        <div className="max-w-7xl mx-auto flex items-center justify-between">
          <div className="flex items-center gap-6">
            <Link to="/" className="text-xl font-bold text-budgie-700 hover:text-budgie-800">
              Budgie
            </Link>
            <nav className="flex gap-1">
              <Link to="/" className="px-3 py-2 text-sm text-slate-600 hover:text-budgie-700 hover:bg-budgie-50 rounded">
                Dashboard
              </Link>
              <Link to="/nodes" className="px-3 py-2 text-sm text-slate-600 hover:text-budgie-700 hover:bg-budgie-50 rounded">
                Nodes
              </Link>
              <Link to="/workloads" className="px-3 py-2 text-sm text-slate-600 hover:text-budgie-700 hover:bg-budgie-50 rounded">
                Workloads
              </Link>
              <Link to="/events" className="px-3 py-2 text-sm text-slate-600 hover:text-budgie-700 hover:bg-budgie-50 rounded">
                Events
              </Link>
            </nav>
          </div>
          <span className="text-xs text-slate-400 font-mono">v0.0.0-dev</span>
        </div>
      </header>
      <main className="max-w-7xl mx-auto px-6 py-6">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/nodes" element={<Nodes />} />
          <Route path="/workloads" element={<Workloads />} />
          <Route path="/events" element={<Events />} />
        </Routes>
      </main>
    </div>
  );
}

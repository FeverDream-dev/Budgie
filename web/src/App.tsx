export default function App() {
  return (
    <div className="min-h-screen bg-slate-50">
      <header className="bg-white border-b border-slate-200 px-6 py-4">
        <div className="max-w-7xl mx-auto flex items-center justify-between">
          <h1 className="text-xl font-bold text-budgie-700">Budgie</h1>
          <span className="text-sm text-slate-500">v0.0.0-dev</span>
        </div>
      </header>
      <main className="max-w-7xl mx-auto px-6 py-8">
        <div className="bg-white rounded-lg border border-slate-200 p-8 text-center">
          <h2 className="text-lg font-semibold text-slate-700 mb-2">
            Budgie is starting up...
          </h2>
          <p className="text-slate-500">
            The Budgie daemon is not running yet. Start it with{" "}
            <code className="bg-slate-100 px-2 py-1 rounded text-sm">
              budgie daemon
            </code>
          </p>
        </div>
      </main>
    </div>
  );
}

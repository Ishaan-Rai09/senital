"use client";

import { useState } from "react";
import { addAPIKey, revokeAPIKey } from "@/services/gateway";

const PROVIDERS = ["openai", "anthropic", "gemini", "generic"] as const;

export default function APIKeysPage() {
  const [keys, setKeys] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({
    label: "",
    provider: "openai",
    api_key: "",
    rpm_limit: 60,
    rph_limit: 1000,
    daily_cost_limit: 10,
  });
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError("");
    setSuccess("");
    try {
      const result = await addAPIKey(form);
      setKeys((prev) => [result, ...prev]);
      setSuccess(`Key "${result.label}" added successfully.`);
      setShowForm(false);
      setForm({ label: "", provider: "openai", api_key: "", rpm_limit: 60, rph_limit: 1000, daily_cost_limit: 10 });
    } catch (err: any) {
      setError(err.message ?? "Failed to add key");
    } finally {
      setLoading(false);
    }
  }

  async function handleRevoke(id: string) {
    if (!confirm("Revoke this API key? This cannot be undone.")) return;
    await revokeAPIKey(id);
    setKeys((prev) => prev.map((k) => (k.id === id ? { ...k, status: "revoked" } : k)));
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">API Keys</h2>
        <button
          onClick={() => setShowForm((v) => !v)}
          className="text-sm rounded-md bg-primary text-primary-foreground px-4 py-2 hover:opacity-90 transition"
        >
          {showForm ? "Cancel" : "+ Add Key"}
        </button>
      </div>

      {error && <p className="text-sm text-destructive">{error}</p>}
      {success && <p className="text-sm text-green-500">{success}</p>}

      {/* Add key form */}
      {showForm && (
        <form onSubmit={handleAdd} className="rounded-xl border border-border bg-card p-6 space-y-4">
          <h3 className="text-sm font-semibold text-muted-foreground">Add Provider API Key</h3>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Field label="Label">
              <input
                required
                value={form.label}
                onChange={(e) => setForm({ ...form, label: e.target.value })}
                className="input"
                placeholder="My OpenAI key"
              />
            </Field>

            <Field label="Provider">
              <select
                value={form.provider}
                onChange={(e) => setForm({ ...form, provider: e.target.value })}
                className="input"
              >
                {PROVIDERS.map((p) => (
                  <option key={p} value={p}>{p}</option>
                ))}
              </select>
            </Field>

            <Field label="API Key" className="sm:col-span-2">
              <input
                required
                type="password"
                value={form.api_key}
                onChange={(e) => setForm({ ...form, api_key: e.target.value })}
                className="input font-mono"
                placeholder="sk-..."
              />
            </Field>

            <Field label="RPM Limit">
              <input
                type="number"
                min={1}
                value={form.rpm_limit}
                onChange={(e) => setForm({ ...form, rpm_limit: Number(e.target.value) })}
                className="input"
              />
            </Field>

            <Field label="Daily Cost Limit ($)">
              <input
                type="number"
                min={0.01}
                step={0.01}
                value={form.daily_cost_limit}
                onChange={(e) => setForm({ ...form, daily_cost_limit: Number(e.target.value) })}
                className="input"
              />
            </Field>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="text-sm rounded-md bg-primary text-primary-foreground px-6 py-2 hover:opacity-90 disabled:opacity-50 transition"
          >
            {loading ? "Saving..." : "Save Key"}
          </button>
        </form>
      )}

      {/* Key table */}
      {keys.length === 0 ? (
        <p className="text-sm text-muted-foreground">No keys yet. Add your first provider key above.</p>
      ) : (
        <div className="rounded-xl border border-border overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-muted text-muted-foreground">
              <tr>
                <th className="px-4 py-3 text-left font-medium">Label</th>
                <th className="px-4 py-3 text-left font-medium">Provider</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-left font-medium">RPM</th>
                <th className="px-4 py-3 text-left font-medium">Daily Limit</th>
                <th className="px-4 py-3 text-left font-medium">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {keys.map((k) => (
                <tr key={k.id} className="hover:bg-muted/40">
                  <td className="px-4 py-3">{k.label}</td>
                  <td className="px-4 py-3 capitalize">{k.provider}</td>
                  <td className="px-4 py-3">
                    <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${
                      k.status === "active"
                        ? "bg-green-900/40 text-green-400"
                        : "bg-red-900/40 text-red-400"
                    }`}>
                      {k.status}
                    </span>
                  </td>
                  <td className="px-4 py-3">{k.rpm_limit}</td>
                  <td className="px-4 py-3">${k.daily_cost_limit}</td>
                  <td className="px-4 py-3">
                    {k.status === "active" && (
                      <button
                        onClick={() => handleRevoke(k.id)}
                        className="text-xs text-destructive hover:underline"
                      >
                        Revoke
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function Field({
  label,
  children,
  className = "",
}: {
  label: string;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <label className={`flex flex-col gap-1.5 ${className}`}>
      <span className="text-xs font-medium text-muted-foreground">{label}</span>
      {children}
    </label>
  );
}

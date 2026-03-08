import { getUsage, getAlerts } from "@/services/gateway";
import UsageChart from "@/components/UsageChart";
import StatCard from "@/components/StatCard";

export default async function OverviewPage() {
  const [usage, alerts] = await Promise.all([getUsage(), getAlerts()]);

  const unresolvedAlerts = alerts.alerts?.filter((a: any) => !a.resolved).length ?? 0;

  return (
    <div className="space-y-8">
      <h2 className="text-2xl font-bold">Overview</h2>

      {/* Stat cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        <StatCard label="Total Requests (24h)" value={usage.total_requests?.toLocaleString() ?? "—"} />
        <StatCard label="Total Tokens (24h)" value={usage.total_tokens?.toLocaleString() ?? "—"} />
        <StatCard
          label="Total Cost (24h)"
          value={usage.total_cost !== undefined ? `$${Number(usage.total_cost).toFixed(4)}` : "—"}
        />
        <StatCard label="Active Alerts" value={unresolvedAlerts} highlight={unresolvedAlerts > 0} />
      </div>

      {/* Usage chart */}
      <div className="rounded-xl border border-border bg-card p-6">
        <h3 className="text-sm font-semibold text-muted-foreground mb-4">Requests per Hour</h3>
        <UsageChart breakdown={usage.breakdown ?? []} />
      </div>
    </div>
  );
}

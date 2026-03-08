import { getAlerts } from "@/services/gateway";
import AlertBadge from "@/components/AlertBadge";

export default async function AlertsPage() {
  const data = await getAlerts();
  const alerts = data.alerts ?? [];

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">Alerts</h2>

      {alerts.length === 0 ? (
        <p className="text-muted-foreground text-sm">No alerts yet. 🎉</p>
      ) : (
        <div className="space-y-3">
          {alerts.map((alert: any) => (
            <div
              key={alert.id}
              className="flex items-start gap-4 rounded-xl border border-border bg-card p-4"
            >
              <AlertBadge type={alert.alert_type} />
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium truncate">{alert.message}</p>
                <p className="text-xs text-muted-foreground mt-0.5">
                  {new Date(alert.created_at).toLocaleString()}
                </p>
              </div>
              {alert.resolved && (
                <span className="text-xs text-green-500 font-medium shrink-0">Resolved</span>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

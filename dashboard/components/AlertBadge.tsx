const ALERT_COLORS: Record<string, string> = {
  anomaly_detected: "bg-yellow-900/40 text-yellow-400",
  cost_spike: "bg-orange-900/40 text-orange-400",
  rate_limit_exceeded: "bg-blue-900/40 text-blue-400",
  ip_blocked: "bg-red-900/40 text-red-400",
  key_paused: "bg-red-900/40 text-red-400",
};

export default function AlertBadge({ type }: { type: string }) {
  const classes = ALERT_COLORS[type] ?? "bg-muted text-muted-foreground";
  const label = type.replace(/_/g, " ");
  return (
    <span className={`shrink-0 text-xs font-medium px-2 py-1 rounded-full ${classes}`}>
      {label}
    </span>
  );
}

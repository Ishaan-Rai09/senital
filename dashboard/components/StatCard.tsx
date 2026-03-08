interface StatCardProps {
  label: string;
  value: string | number;
  highlight?: boolean;
}

export default function StatCard({ label, value, highlight }: StatCardProps) {
  return (
    <div className={`rounded-xl border p-5 ${highlight ? "border-destructive bg-destructive/10" : "border-border bg-card"}`}>
      <p className="text-xs text-muted-foreground font-medium">{label}</p>
      <p className={`text-3xl font-bold mt-1 ${highlight ? "text-destructive" : ""}`}>{value}</p>
    </div>
  );
}

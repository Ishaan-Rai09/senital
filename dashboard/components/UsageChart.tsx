"use client";

import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";

interface BreakdownItem {
  hour: string;
  requests: number;
  tokens: number;
}

interface UsageChartProps {
  breakdown: BreakdownItem[];
}

export default function UsageChart({ breakdown }: UsageChartProps) {
  const data = breakdown
    .slice()
    .reverse()
    .map((item) => ({
      hour: new Date(item.hour).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      requests: item.requests,
      tokens: item.tokens,
    }));

  if (data.length === 0) {
    return (
      <div className="h-48 flex items-center justify-center text-sm text-muted-foreground">
        No data yet. Proxy your first request to see it here.
      </div>
    );
  }

  return (
    <ResponsiveContainer width="100%" height={220}>
      <LineChart data={data} margin={{ top: 5, right: 16, left: -8, bottom: 0 }}>
        <CartesianGrid strokeDasharray="3 3" stroke="hsl(var(--border))" />
        <XAxis
          dataKey="hour"
          tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
          tickLine={false}
          axisLine={false}
        />
        <YAxis
          tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
          tickLine={false}
          axisLine={false}
        />
        <Tooltip
          contentStyle={{
            background: "hsl(var(--card))",
            border: "1px solid hsl(var(--border))",
            borderRadius: 8,
            color: "hsl(var(--foreground))",
          }}
        />
        <Line
          type="monotone"
          dataKey="requests"
          stroke="hsl(var(--primary))"
          strokeWidth={2}
          dot={false}
          name="Requests"
        />
      </LineChart>
    </ResponsiveContainer>
  );
}

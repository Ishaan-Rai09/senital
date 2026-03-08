import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

const inter = Inter({ subsets: ["latin"] });

export const metadata: Metadata = {
  title: "Sentinel — API Key Security Gateway",
  description: "Monitor usage, detect spikes, and block suspicious AI API traffic.",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark">
      <body className={inter.className}>
        <div className="flex min-h-screen bg-background">
          {/* Sidebar */}
          <nav className="w-60 shrink-0 border-r border-border p-4 flex flex-col gap-1">
            <h1 className="text-lg font-bold text-primary mb-6 px-2">⚔ Sentinel</h1>
            <NavLink href="/">Overview</NavLink>
            <NavLink href="/alerts">Alerts</NavLink>
            <NavLink href="/api-keys">API Keys</NavLink>
          </nav>
          {/* Main */}
          <main className="flex-1 p-8 overflow-auto">{children}</main>
        </div>
      </body>
    </html>
  );
}

function NavLink({ href, children }: { href: string; children: React.ReactNode }) {
  return (
    <a
      href={href}
      className="rounded-md px-3 py-2 text-sm text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
    >
      {children}
    </a>
  );
}

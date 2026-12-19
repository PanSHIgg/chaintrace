import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "ChainTrace · EVM Explorer",
  description: "Multi-chain EVM block explorer, account monitoring, and fund flow tracing",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="dark">
      <body className="min-h-screen bg-[#09090b] text-zinc-100 selection:bg-blue-500/30 selection:text-zinc-100">
        {children}
      </body>
    </html>
  );
}

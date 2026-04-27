import type { Metadata } from "next";
import "./globals.css";
import "./styles/visual-refactor.css";

export const metadata: Metadata = {
  title: "Vikings",
  description: "Minimal reboot project skeleton with Next.js and Go API.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}

import type { Metadata } from "next";
import "./globals.css";
import "@fontsource/inter/400.css";

export const metadata: Metadata = {
  title: "Supplier Management",
  description: "ERP Supplier Management",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
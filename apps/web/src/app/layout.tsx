import type { Metadata } from "next";
import { AuthProvider } from "@/features/auth/AuthProvider";
import { bodyFont, displayFont } from "@/lib/fonts";
import "./globals.css";

export const metadata: Metadata = {
  title: "Kika — Different places. One movie. Together.",
  description:
    "Kika is a social movie-watching platform for discovering films and watching them together in real time.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={`${displayFont.variable} ${bodyFont.variable} antialiased`}>
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}

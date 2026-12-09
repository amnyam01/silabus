import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Silabus",
  description: "Вход и регистрация в Silabus",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="ru" className="h-full antialiased">
      <body className="min-h-full font-sans">{children}</body>
    </html>
  );
}

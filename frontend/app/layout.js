import "./globals.css";

export const metadata = {
  title: "TaskFlow | Task Management Application",
  description:
    "A full-stack task management application built with Next.js, Go, Gin, and PostgreSQL.",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>{children}</body>
    </html>
  );
}
import Link from "next/link";
import {
  ArrowRight,
  CheckCircle2,
  ListTodo,
  Lock,
  Search,
  ShieldCheck,
} from "lucide-react";

const features = [
  {
    icon: ListTodo,
    title: "Complete Task CRUD",
    description:
      "Create, update, complete, delete, filter, search, sort, and paginate tasks from one clean dashboard.",
  },
  {
    icon: Lock,
    title: "Secure Authentication",
    description:
      "JWT-based authentication with HTTP-only cookies and protected task routes.",
  },
  {
    icon: ShieldCheck,
    title: "User-wise Authorization",
    description:
      "Users can only access their own tasks, while admins can view all user tasks.",
  },
  {
    icon: Search,
    title: "Search, Filter & Sort",
    description:
      "Search by title, filter by status, and sort by due date, priority, or created date.",
  },
];

export default function HomePage() {
  return (
    <main className="min-h-screen bg-slate-50 text-slate-950">
      <section className="mx-auto flex min-h-screen max-w-7xl flex-col px-6 py-8">
        <nav className="flex items-center justify-between">
          <Link href="/" className="flex items-center gap-2">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-blue-600 text-white">
              <CheckCircle2 size={22} />
            </div>
            <span className="text-xl font-bold tracking-tight">TaskFlow</span>
          </Link>

          <div className="flex items-center gap-3">
            <Link
              href="/login"
              className="rounded-xl px-4 py-2 text-sm font-semibold text-slate-700 transition hover:bg-slate-200"
            >
              Login
            </Link>
            <Link
              href="/signup"
              className="rounded-xl bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm transition hover:bg-blue-700"
            >
              Sign up
            </Link>
          </div>
        </nav>

        <div className="grid flex-1 items-center gap-12 py-16 lg:grid-cols-2">
          <div>
            <div className="mb-5 inline-flex items-center rounded-full border border-blue-200 bg-blue-50 px-4 py-2 text-sm font-medium text-blue-700">
              Full-stack assessment project
            </div>

            <h1 className="max-w-3xl text-4xl font-extrabold tracking-tight text-slate-950 sm:text-5xl lg:text-6xl">
              Manage tasks with a secure, fast, and production-ready workflow.
            </h1>

            <p className="mt-6 max-w-2xl text-lg leading-8 text-slate-600">
              TaskFlow is a full-stack task management application built with
              Next.js, Go, Gin, PostgreSQL, JWT authentication, role-based
              access, activity logs, and a clean responsive dashboard.
            </p>

            <div className="mt-8 flex flex-col gap-4 sm:flex-row">
              <Link
                href="/signup"
                className="inline-flex items-center justify-center gap-2 rounded-xl bg-blue-600 px-6 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-blue-700"
              >
                Get started
                <ArrowRight size={18} />
              </Link>

              <Link
                href="/login"
                className="inline-flex items-center justify-center rounded-xl border border-slate-300 bg-white px-6 py-3 text-sm font-semibold text-slate-800 transition hover:bg-slate-100"
              >
                Existing user login
              </Link>
            </div>
          </div>

          <div className="rounded-3xl border border-slate-200 bg-white p-6 shadow-xl">
            <div className="mb-5 flex items-center justify-between border-b border-slate-200 pb-4">
              <div>
                <p className="text-sm font-medium text-slate-500">
                  Today&apos;s Progress
                </p>
                <h2 className="text-2xl font-bold text-slate-950">
                  Project Tasks
                </h2>
              </div>
              <span className="rounded-full bg-green-100 px-3 py-1 text-xs font-bold text-green-700">
                Live
              </span>
            </div>

            <div className="space-y-4">
              {[
                ["Build Next.js dashboard", "In Progress", "HIGH"],
                ["Implement JWT auth", "Todo", "HIGH"],
                ["Add PostgreSQL models", "Todo", "MEDIUM"],
                ["Write integration tests", "Todo", "MEDIUM"],
              ].map(([title, status, priority]) => (
                <div
                  key={title}
                  className="rounded-2xl border border-slate-200 bg-slate-50 p-4"
                >
                  <div className="flex items-start justify-between gap-4">
                    <div>
                      <h3 className="font-semibold text-slate-900">{title}</h3>
                      <p className="mt-1 text-sm text-slate-500">
                        Due this week
                      </p>
                    </div>
                    <span className="rounded-full bg-blue-100 px-3 py-1 text-xs font-bold text-blue-700">
                      {priority}
                    </span>
                  </div>
                  <div className="mt-4 flex items-center justify-between">
                    <span className="text-sm font-medium text-slate-600">
                      {status}
                    </span>
                    <div className="h-2 w-28 overflow-hidden rounded-full bg-slate-200">
                      <div className="h-full w-2/3 rounded-full bg-blue-600" />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <section className="grid gap-4 pb-8 sm:grid-cols-2 lg:grid-cols-4">
          {features.map((feature) => {
            const Icon = feature.icon;

            return (
              <div
                key={feature.title}
                className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
              >
                <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-blue-50 text-blue-600">
                  <Icon size={22} />
                </div>
                <h3 className="font-bold text-slate-950">{feature.title}</h3>
                <p className="mt-2 text-sm leading-6 text-slate-600">
                  {feature.description}
                </p>
              </div>
            );
          })}
        </section>
      </section>
    </main>
  );
}
"use client";

/* eslint-disable react-hooks/set-state-in-effect */

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  CheckCircle2,
  Edit,
  Loader2,
  LogOut,
  Plus,
  Search,
  Trash2,
} from "lucide-react";

import { authApi } from "@/lib/auth.api";
import { taskApi } from "@/lib/task.api";
import { SORT_OPTIONS, STATUS_OPTIONS } from "@/constants/task.constants";

export default function DashboardPage() {
  const [user, setUser] = useState(null);
  const [tasks, setTasks] = useState([]);

  const [pagination, setPagination] = useState({
    page: 1,
    limit: 5,
    total: 0,
    totalPages: 1,
  });

  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("ALL");
  const [sort, setSort] = useState("createdAt_desc");

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  const sortParams = useMemo(() => {
    const [sortBy, order] = sort.split("_");
    return { sortBy, order };
  }, [sort]);

  const fetchTasks = async (page = 1) => {
    try {
      setIsLoading(true);
      setError("");

      const response = await taskApi.getTasks({
        page,
        limit: pagination.limit,
        search,
        status,
        sortBy: sortParams.sortBy,
        order: sortParams.order,
      });

      setTasks(response.data.tasks || []);
      setPagination(response.data.pagination);
    } catch (err) {
      setError(err.message || "Failed to fetch tasks");
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    const checkAuth = async () => {
      try {
        const response = await authApi.getCurrentUser();
        setUser(response.data.user);
      } catch {
        window.location.href = "/login";
      }
    };

    checkAuth();
  }, []);

  useEffect(() => {
    fetchTasks(1);
  }, [search, status, sort]);

  const handleLogout = async () => {
    try {
      await authApi.logout();
      window.location.href = "/login";
    } catch {
      window.location.href = "/login";
    }
  };

  const handleComplete = async (taskId) => {
    try {
      setError("");
      await taskApi.markComplete(taskId);
      await fetchTasks(pagination.page);
    } catch (err) {
      setError(err.message || "Failed to complete task");
    }
  };

  const handleDelete = async (taskId) => {
    const confirmed = window.confirm("Are you sure you want to delete this task?");
    if (!confirmed) return;

    try {
      setError("");
      await taskApi.deleteTask(taskId);
      await fetchTasks(pagination.page);
    } catch (err) {
      setError(err.message || "Failed to delete task");
    }
  };

  const getStatusClass = (taskStatus) => {
    switch (taskStatus) {
      case "COMPLETED":
        return "bg-green-100 text-green-700";
      case "IN_PROGRESS":
        return "bg-blue-100 text-blue-700";
      default:
        return "bg-slate-100 text-slate-700";
    }
  };

  const getPriorityClass = (priority) => {
    switch (priority) {
      case "HIGH":
        return "bg-red-100 text-red-700";
      case "MEDIUM":
        return "bg-yellow-100 text-yellow-700";
      default:
        return "bg-slate-100 text-slate-700";
    }
  };

  return (
    <main className="min-h-screen bg-slate-50 text-slate-950">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl flex-col gap-4 px-4 py-5 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <Link href="/" className="flex items-center gap-2 text-xl font-bold">
              <CheckCircle2 className="h-7 w-7 text-blue-600" />
              TaskFlow
            </Link>

            <p className="mt-1 text-sm text-slate-600">
              Welcome{user?.name ? `, ${user.name}` : ""}. Manage your tasks here.
            </p>
          </div>

          <div className="flex gap-3">
            <Link
              href="/tasks/new"
              className="inline-flex items-center justify-center gap-2 rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700"
            >
              <Plus size={18} />
              New Task
            </Link>

            <button
              onClick={handleLogout}
              className="inline-flex items-center justify-center gap-2 rounded-xl border border-slate-300 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-100"
            >
              <LogOut size={18} />
              Logout
            </button>
          </div>
        </div>
      </header>

      <section className="mx-auto max-w-7xl px-4 py-8">
        <div className="grid gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm md:grid-cols-4">
          <div className="relative md:col-span-2">
            <Search className="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-slate-400" />

            <input
              type="text"
              placeholder="Search by title..."
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              className="w-full rounded-xl border border-slate-300 py-3 pl-10 pr-4 outline-none focus:border-blue-500 focus:ring-4 focus:ring-blue-100"
            />
          </div>

          <select
            value={status}
            onChange={(event) => setStatus(event.target.value)}
            className="rounded-xl border border-slate-300 px-4 py-3 outline-none focus:border-blue-500 focus:ring-4 focus:ring-blue-100"
          >
            {STATUS_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>

          <select
            value={sort}
            onChange={(event) => setSort(event.target.value)}
            className="rounded-xl border border-slate-300 px-4 py-3 outline-none focus:border-blue-500 focus:ring-4 focus:ring-blue-100"
          >
            {SORT_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </div>

        {error && (
          <div className="mt-6 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {error}
          </div>
        )}

        {isLoading ? (
          <div className="mt-10 flex items-center justify-center gap-3 text-slate-600">
            <Loader2 className="h-6 w-6 animate-spin" />
            Loading tasks...
          </div>
        ) : tasks.length === 0 ? (
          <div className="mt-10 rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center">
            <h2 className="text-xl font-bold">No tasks found</h2>
            <p className="mt-2 text-slate-600">
              Create your first task or change your filters.
            </p>
          </div>
        ) : (
          <div className="mt-8 grid gap-4">
            {tasks.map((task) => (
              <article
                key={task.id}
                className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
              >
                <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                  <div>
                    <h2 className="text-xl font-bold">{task.title}</h2>

                    <p className="mt-2 text-sm text-slate-600">
                      {task.description || "No description added."}
                    </p>

                    <div className="mt-4 flex flex-wrap gap-2">
                      <span
                        className={`rounded-full px-3 py-1 text-xs font-semibold ${getStatusClass(
                          task.status
                        )}`}
                      >
                        {task.status?.replace("_", " ")}
                      </span>

                      <span
                        className={`rounded-full px-3 py-1 text-xs font-semibold ${getPriorityClass(
                          task.priority
                        )}`}
                      >
                        {task.priority}
                      </span>

                      {task.dueDate && (
                        <span className="rounded-full bg-slate-100 px-3 py-1 text-xs font-semibold text-slate-700">
                          Due: {new Date(task.dueDate).toLocaleDateString()}
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="flex flex-wrap gap-2">
                    {task.status !== "COMPLETED" && (
                      <button
                        onClick={() => handleComplete(task.id)}
                        className="rounded-xl bg-green-600 px-3 py-2 text-sm font-semibold text-white hover:bg-green-700"
                      >
                        Complete
                      </button>
                    )}

                    <Link
                      href={`/tasks/${task.id}/edit`}
                      className="inline-flex items-center gap-1 rounded-xl border border-slate-300 px-3 py-2 text-sm font-semibold hover:bg-slate-100"
                    >
                      <Edit size={16} />
                      Edit
                    </Link>

                    <button
                      onClick={() => handleDelete(task.id)}
                      className="inline-flex items-center gap-1 rounded-xl border border-red-200 px-3 py-2 text-sm font-semibold text-red-600 hover:bg-red-50"
                    >
                      <Trash2 size={16} />
                      Delete
                    </button>
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}

        <div className="mt-8 flex items-center justify-between">
          <button
            disabled={pagination.page <= 1}
            onClick={() => fetchTasks(pagination.page - 1)}
            className="rounded-xl border border-slate-300 px-4 py-2 font-semibold disabled:cursor-not-allowed disabled:opacity-50"
          >
            Previous
          </button>

          <p className="text-sm text-slate-600">
            Page {pagination.page} of {pagination.totalPages || 1}
          </p>

          <button
            disabled={pagination.page >= pagination.totalPages}
            onClick={() => fetchTasks(pagination.page + 1)}
            className="rounded-xl border border-slate-300 px-4 py-2 font-semibold disabled:cursor-not-allowed disabled:opacity-50"
          >
            Next
          </button>
        </div>
      </section>
    </main>
  );
}
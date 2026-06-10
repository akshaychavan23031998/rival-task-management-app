"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { Loader2 } from "lucide-react";

import TaskForm from "@/components/TaskForm";
import { taskApi } from "@/lib/task.api";

function formatDateForInput(dateValue) {
  if (!dateValue) return "";

  return new Date(dateValue).toISOString().split("T")[0];
}

export default function EditTaskPage() {
  const params = useParams();
  const taskId = params.id;

  const [task, setTask] = useState(null);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const fetchTask = async () => {
      try {
        const response = await taskApi.getTaskById(taskId);
        const taskData = response.data.task;

        setTask({
          title: taskData.title || "",
          description: taskData.description || "",
          status: taskData.status || "TODO",
          priority: taskData.priority || "MEDIUM",
          dueDate: formatDateForInput(taskData.dueDate),
        });
      } catch (err) {
        setError(err.message || "Failed to fetch task");
      } finally {
        setIsLoading(false);
      }
    };

    if (taskId) {
      fetchTask();
    }
  }, [taskId]);

  if (isLoading) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-slate-50 text-slate-600">
        <Loader2 className="mr-2 h-6 w-6 animate-spin" />
        Loading task...
      </main>
    );
  }

  if (error) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4">
        <div className="rounded-xl border border-red-200 bg-red-50 px-5 py-4 text-red-700">
          {error}
        </div>
      </main>
    );
  }

  return <TaskForm mode="edit" taskId={taskId} defaultValues={task} />;
}
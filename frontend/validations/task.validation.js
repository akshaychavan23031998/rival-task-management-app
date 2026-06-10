import { z } from "zod";

export const taskSchema = z.object({
  title: z
    .string()
    .min(1, "Title is required")
    .min(3, "Title must be at least 3 characters"),

  description: z
    .string()
    .min(1, "Description is required")
    .min(5, "Description must be at least 5 characters"),

  status: z.enum(["TODO", "IN_PROGRESS", "COMPLETED"], {
    message: "Status is required",
  }),

  priority: z.enum(["LOW", "MEDIUM", "HIGH"], {
    message: "Priority is required",
  }),

  dueDate: z.string().min(1, "Due date is required"),
});
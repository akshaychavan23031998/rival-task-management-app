export const TASK_STATUS = {
  TODO: "TODO",
  IN_PROGRESS: "IN_PROGRESS",
  COMPLETED: "COMPLETED",
};

export const TASK_PRIORITY = {
  LOW: "LOW",
  MEDIUM: "MEDIUM",
  HIGH: "HIGH",
};

export const STATUS_OPTIONS = [
  { label: "All", value: "ALL" },
  { label: "Todo", value: TASK_STATUS.TODO },
  { label: "In Progress", value: TASK_STATUS.IN_PROGRESS },
  { label: "Completed", value: TASK_STATUS.COMPLETED },
];

export const SORT_OPTIONS = [
  { label: "Newest first", value: "createdAt_desc" },
  { label: "Oldest first", value: "createdAt_asc" },
  { label: "Due date ascending", value: "dueDate_asc" },
  { label: "Due date descending", value: "dueDate_desc" },
  { label: "Priority high to low", value: "priority_desc" },
  { label: "Priority low to high", value: "priority_asc" },
];
import api from "@/lib/api";

export const taskApi = {
  getTasks: async (queryParams = {}) => {
    const response = await api.get("/tasks", {
      params: queryParams,
    });
    return response.data;
  },

  getTaskById: async (taskId) => {
    const response = await api.get(`/tasks/${taskId}`);
    return response.data;
  },

  createTask: async (payload) => {
    const response = await api.post("/tasks", payload);
    return response.data;
  },

  updateTask: async (taskId, payload) => {
    const response = await api.patch(`/tasks/${taskId}`, payload);
    return response.data;
  },

  deleteTask: async (taskId) => {
    const response = await api.delete(`/tasks/${taskId}`);
    return response.data;
  },

  markComplete: async (taskId) => {
    const response = await api.patch(`/tasks/${taskId}/complete`);
    return response.data;
  },

  getTaskActivity: async (taskId) => {
    const response = await api.get(`/tasks/${taskId}/activity`);
    return response.data;
  },
};
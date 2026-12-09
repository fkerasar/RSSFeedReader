import axios from "axios";

const apiURL = import.meta.env.VITE_API_URL || "http://localhost:8080";

const client = axios.create({
  baseURL: apiURL,
  headers: {
    "Content-Type": "application/json",
  },
});

export async function addSubscription(url) {
  try {
    const response = await client.post("/subscriptions", { url });
    return response.data;
  } catch (error) {
    console.error("addSubscription error:", error);
    throw error;
  }
}

export async function getSubscriptions() {
  try {
    const response = await client.get("/subscriptions");
    return response.data.subscriptions || [];
  } catch (error) {
    console.error("getSubscriptions error:", error);
    throw error;
  }
}

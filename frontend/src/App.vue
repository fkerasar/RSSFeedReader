<template>
  <div id="app">
    <header>
      <h1>RSS Feed Reader</h1>
      <p>Add feed subscriptions below</p>
    </header>

    <main>
      <SubscriptionForm @submit="submitURL" />
      <SubscriptionList :subscriptions="subscriptions" />
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import SubscriptionForm from "./components/SubscriptionForm.vue";
import SubscriptionList from "./components/SubscriptionList.vue";
import { addSubscription, getSubscriptions } from "./services/api.js";

const subscriptions = ref([]);
const loading = ref(false);

onMounted(async () => {
  await fetchSubscriptions();
});

async function fetchSubscriptions() {
  try {
    subscriptions.value = await getSubscriptions();
  } catch (error) {
    console.error("Failed to fetch subscriptions:", error);
  }
}

async function submitURL(url) {
  if (!url.trim()) {
    alert("URL cannot be empty");
    return;
  }

  loading.value = true;
  try {
    await addSubscription(url);
    await fetchSubscriptions();
  } catch (error) {
    console.error("Failed to add subscription:", error);
    alert(
      `Error: ${error.response?.data?.error || error.message || "Unknown error"}`,
    );
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-align: center;
  color: #2c3e50;
  margin-top: 60px;
}

header {
  margin-bottom: 2rem;
}

header h1 {
  color: #42b983;
  margin-bottom: 0.5rem;
}

main {
  max-width: 600px;
  margin: 0 auto;
  padding: 0 20px;
}
</style>

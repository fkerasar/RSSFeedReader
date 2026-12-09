<template>
  <div class="subscription-list">
    <h2>Subscriptions</h2>
    <div v-if="subscriptions.length === 0" class="empty-state">
      <p>No subscriptions yet. Add one above!</p>
    </div>
    <ul v-else class="subscription-items">
      <li v-for="sub in subscriptions" :key="sub.id" class="subscription-item">
        <span class="subscription-url">{{ sub.url }}</span>
        <span class="subscription-time">{{ formatTime(sub.added_at) }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup>
defineProps({
  subscriptions: {
    type: Array,
    default: () => [],
  },
});

const formatTime = (timestamp) => {
  try {
    return new Date(timestamp).toLocaleString();
  } catch {
    return "Unknown";
  }
};
</script>

<style scoped>
.subscription-list {
  margin-top: 2rem;
  padding: 1rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  background-color: #f9f9f9;
}

.subscription-list h2 {
  margin-top: 0;
  color: #2c3e50;
  font-size: 1.3rem;
}

.empty-state {
  color: #999;
  font-style: italic;
}

.subscription-items {
  list-style: none;
  padding: 0;
  margin: 0;
}

.subscription-item {
  padding: 0.75rem;
  margin-bottom: 0.5rem;
  background-color: white;
  border-left: 4px solid #42b983;
  display: flex;
  justify-content: space-between;
  align-items: center;
  word-break: break-word;
}

.subscription-url {
  flex: 1;
  font-weight: 500;
  color: #2c3e50;
}

.subscription-time {
  font-size: 0.85rem;
  color: #999;
  margin-left: 1rem;
  white-space: nowrap;
}
</style>

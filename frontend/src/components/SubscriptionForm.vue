<template>
  <div class="subscription-form">
    <form @submit.prevent="handleSubmit">
      <div class="form-group">
        <label for="url-input">Feed URL:</label>
        <input
          id="url-input"
          v-model="url"
          type="text"
          placeholder="https://example.com/feed.xml"
          required
        />
      </div>
      <button type="submit" :disabled="!url.trim()">Add Subscription</button>
    </form>
  </div>
</template>

<script setup>
import { ref } from "vue";

const url = ref("");

const emit = defineEmits(["submit"]);

const handleSubmit = () => {
  if (!url.value.trim()) {
    return;
  }

  emit("submit", url.value);
  url.value = "";
};
</script>

<style scoped>
.subscription-form {
  margin-bottom: 2rem;
  padding: 1.5rem;
  background-color: #f5f5f5;
  border-radius: 4px;
  border: 1px solid #ddd;
}

.form-group {
  margin-bottom: 1rem;
  display: flex;
  flex-direction: column;
}

label {
  margin-bottom: 0.5rem;
  font-weight: 600;
  color: #2c3e50;
}

input[type="text"] {
  padding: 0.75rem;
  font-size: 1rem;
  border: 1px solid #bbb;
  border-radius: 4px;
  font-family: inherit;
}

input[type="text"]:focus {
  outline: none;
  border-color: #42b983;
  box-shadow: 0 0 5px rgba(66, 185, 131, 0.3);
}

button {
  padding: 0.75rem 1.5rem;
  font-size: 1rem;
  font-weight: 600;
  color: white;
  background-color: #42b983;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

button:hover:not(:disabled) {
  background-color: #369970;
}

button:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}
</style>

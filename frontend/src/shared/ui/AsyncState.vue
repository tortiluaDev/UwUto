<script setup>
defineProps({
  loading: Boolean,
  error: [Object, String],
  empty: Boolean,
  message: { type: String, default: "Здесь пока ничего нет" },
  action: String,
});
defineEmits(["retry"]);
</script>
<template>
  <div v-if="loading" class="state" role="status">
    <span class="spinner"></span>Загружаем…
  </div>
  <div v-else-if="error" class="state error" role="alert">
    <p>{{ error.message || error }}</p>
    <button class="button secondary" @click="$emit('retry')">
      Попробовать ещё раз
    </button>
  </div>
  <div v-else-if="empty" class="state">
    <Icon name="search" :size="32" />
    <h3>{{ message }}</h3>
    <p v-if="action">{{ action }}</p>
  </div>
</template>

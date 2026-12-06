<script setup lang="ts">
defineProps<{ message?: string }>();
</script>

<template>
    <p v-if="message" class="text-sm text-bad">{{ message }}</p>
</template>

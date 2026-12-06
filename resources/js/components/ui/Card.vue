<script setup lang="ts">
defineProps<{ title: string; description?: string; tone?: 'default' | 'danger' }>();
</script>

<template>
    <section
        class="grid gap-6 rounded-xl border bg-white p-6 md:grid-cols-3 dark:bg-zinc-900"
        :class="tone === 'danger' ? 'border-red-200 dark:border-red-900' : 'border-zinc-200 dark:border-zinc-800'"
    >
        <header>
            <h2 class="font-semibold" :class="tone === 'danger' ? 'text-red-700 dark:text-red-400' : ''">
                {{ title }}
            </h2>
            <p v-if="description" class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">{{ description }}</p>
        </header>
        <div class="md:col-span-2">
            <slot />
        </div>
    </section>
</template>

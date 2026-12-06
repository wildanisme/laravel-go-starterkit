<script setup lang="ts">
defineProps<{ title: string; description?: string; tone?: 'default' | 'danger' }>();
</script>

<template>
    <section
        class="grid gap-x-10 gap-y-5 border-t py-8 first:border-t-0 first:pt-0 md:grid-cols-[minmax(0,16rem)_minmax(0,1fr)]"
        :class="tone === 'danger' ? 'border-bad/40' : 'border-rule'"
    >
        <header>
            <h2 class="text-section" :class="tone === 'danger' ? 'text-bad' : ''">{{ title }}</h2>
            <p v-if="description" class="mt-1.5 text-sm text-muted">{{ description }}</p>
        </header>
        <div class="min-w-0">
            <slot />
        </div>
    </section>
</template>

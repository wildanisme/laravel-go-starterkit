<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import PublicLayout from '@/layouts/PublicLayout.vue';
import type { PublicProps, SharedProps } from '@/types';

const page = usePage<SharedProps & PublicProps>();
const site = computed(() => page.props.site);
const description = computed(() => page.props.public?.description ?? '');
</script>

<template>
    <PublicLayout>
        <section class="mx-auto grid w-full max-w-6xl gap-6 px-4 py-20 sm:px-6 sm:py-28">
            <h1 class="max-w-3xl text-4xl text-balance sm:text-6xl">{{ site.name }}</h1>
            <p v-if="site.tagline" class="max-w-2xl text-xl text-muted text-pretty">{{ site.tagline }}</p>
            <p v-if="description" class="max-w-2xl text-pretty">{{ description }}</p>
        </section>
    </PublicLayout>
</template>

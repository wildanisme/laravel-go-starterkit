<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { usePage } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';

import type { SharedProps } from '@/types';

import laravel from '../../images/laravel.svg';
import sky from '../../images/sky.webp';

defineProps<{
    laravelVersion: string;
}>();

const docs = 'https://laravel.com/go/docs';
const user = computed(() => usePage<SharedProps>().props.auth?.user);
const registration = computed(() => usePage<SharedProps>().props.features?.registration);

const canvas = ref<HTMLCanvasElement | null>(null);
const rendering = ref(false);
let stop: (() => void) | undefined;
let cancelled = false;

onMounted(() => {
    import('../welcome/terrain')
        .then(({ renderTerrain }) => renderTerrain(canvas.value!))
        .then((dispose) => {
            if (cancelled) return dispose();
            stop = dispose;
            rendering.value = true;
        })
        .catch(() => undefined);
});

onUnmounted(() => {
    cancelled = true;
    stop?.();
});
</script>

<template>
    <div class="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-paper text-muted">
        <div
            v-if="!rendering"
            class="absolute inset-0 bg-cover bg-top bg-no-repeat opacity-20"
            :style="{ backgroundImage: `url(${sky})` }"
        />
        <canvas ref="canvas" aria-hidden="true" class="pointer-events-none absolute inset-0 size-full" />

        <nav class="absolute top-6 right-6 z-10 flex items-center gap-2 text-sm font-medium">
            <Button v-if="user" :href="admin('/dashboard')">Dashboard</Button>
            <template v-else>
                <Button variant="ghost" :href="admin('/login')">Log in</Button>
                <Button v-if="registration" :href="admin('/register')">Register</Button>
            </template>
        </nav>

        <footer class="absolute inset-x-0 bottom-6 flex items-center justify-center gap-4">
            <img
                :src="laravel"
                alt="Laravel"
                :title="`Laravel for Go v${laravelVersion}`"
                class="h-6 w-auto opacity-65"
            />
            <a
                :href="docs"
                target="_blank"
                rel="noopener"
                class="rounded-chip text-xs font-medium text-muted underline decoration-rule-2 underline-offset-4 transition-colors duration-(--dur-micro) hover:text-ink hover:decoration-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                Documentation
            </a>
        </footer>
    </div>
</template>

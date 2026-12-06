<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, usePage } from '@inertiajs/vue3';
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
    <div
        class="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-[#706f6c]"
    >
        <div
            v-if="!rendering"
            class="absolute inset-0 bg-cover bg-top bg-no-repeat opacity-20"
            :style="{ backgroundImage: `url(${sky})` }"
        />
        <canvas ref="canvas" aria-hidden="true" class="pointer-events-none absolute inset-0 size-full" />

        <nav class="absolute top-6 right-6 z-10 flex items-center gap-2 text-sm font-medium">
            <Link
                v-if="user"
                :href="admin('/dashboard')"
                class="rounded-md bg-zinc-900 px-4 py-2 text-white transition hover:bg-zinc-700"
            >
                Dashboard
            </Link>
            <template v-else>
                <Link :href="admin('/login')" class="rounded-md px-4 py-2 text-zinc-700 transition hover:bg-zinc-900/5"
                    >Log in</Link
                >
                <Link
                    v-if="registration"
                    :href="admin('/register')"
                    class="rounded-md bg-zinc-900 px-4 py-2 text-white transition hover:bg-zinc-700"
                >
                    Register
                </Link>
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
                class="font-medium text-zinc-450 underline decoration-zinc-500/30 underline-offset-4 transition hover:decoration-zinc-500 text-[11px]"
            >
                Documentation
            </a>
        </footer>
    </div>
</template>

<script setup lang="ts">
import { File, FileArchive, FileAudio, FileSpreadsheet, FileText, FileVideo } from 'lucide-vue-next';
import { computed } from 'vue';

import type { Media } from '@/types';

const props = defineProps<{ media: Media; selected?: boolean; disabled?: boolean }>();

const icon = computed(() => {
    const type = props.media.mime_type;
    if (type.startsWith('video/')) return FileVideo;
    if (type.startsWith('audio/')) return FileAudio;
    if (type.includes('sheet') || type.includes('excel') || type === 'text/csv') return FileSpreadsheet;
    if (type === 'application/zip') return FileArchive;
    if (type === 'application/pdf' || type.includes('word') || type.includes('text')) return FileText;

    return File;
});
</script>

<template>
    <button
        type="button"
        :aria-pressed="selected"
        :aria-disabled="disabled || undefined"
        class="group grid w-full content-start gap-2 rounded-card border p-2 text-left transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
        :class="selected ? 'border-accent bg-accent-soft' : 'border-rule hover:border-muted'"
    >
        <span class="grid aspect-square place-items-center overflow-hidden rounded-chip bg-paper-3">
            <img
                v-if="media.mime_type.startsWith('image/')"
                :src="media.url"
                :alt="media.alt"
                loading="lazy"
                class="size-full object-cover"
            />
            <component :is="icon" v-else class="size-8 text-muted" aria-hidden="true" />
        </span>
        <span class="truncate text-xs" :title="media.name">{{ media.name }}</span>
    </button>
</template>

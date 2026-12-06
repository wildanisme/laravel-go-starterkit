<script setup lang="ts" generic="Row extends { id: number }">
import type { Column } from '@/types';

defineProps<{ columns: Column[]; rows: Row[]; empty?: string }>();
</script>

<template>
    <div class="overflow-x-auto rounded-xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
        <table class="w-full text-left text-sm">
            <thead
                class="border-b border-zinc-200 text-xs text-zinc-500 uppercase dark:border-zinc-800 dark:text-zinc-400"
            >
                <tr>
                    <th
                        v-for="column in columns"
                        :key="column.key"
                        scope="col"
                        class="px-4 py-3 font-medium"
                        :class="column.class"
                    >
                        {{ column.label }}
                    </th>
                </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100 dark:divide-zinc-800">
                <tr v-for="row in rows" :key="row.id" class="hover:bg-zinc-50/60 dark:hover:bg-zinc-800/40">
                    <td
                        v-for="column in columns"
                        :key="column.key"
                        class="px-4 py-3 align-middle"
                        :class="column.class"
                    >
                        <slot :name="column.key" :row="row">{{ (row as Record<string, unknown>)[column.key] }}</slot>
                    </td>
                </tr>
                <tr v-if="rows.length === 0">
                    <td :colspan="columns.length" class="px-4 py-12 text-center text-zinc-500 dark:text-zinc-400">
                        {{ empty ?? 'Nothing here yet.' }}
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

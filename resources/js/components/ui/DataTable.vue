<script setup lang="ts" generic="Row extends { id: number }">
import type { Column } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

defineProps<{ columns: Column[]; rows: Row[]; empty?: string }>();
</script>

<template>
    <div class="-mx-1 overflow-x-auto px-1">
        <table class="w-full border-collapse text-left text-sm">
            <thead>
                <tr class="border-b border-rule-2">
                    <th
                        v-for="column in columns"
                        :key="column.key"
                        scope="col"
                        class="h-10 px-3 font-medium whitespace-nowrap text-muted first:pl-0 last:pr-0"
                        :class="column.class"
                    >
                        {{ column.label }}
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr
                    v-for="row in rows"
                    :key="row.id"
                    class="border-b border-rule transition-colors duration-(--dur-micro) hover:bg-paper-3/60"
                >
                    <td
                        v-for="column in columns"
                        :key="column.key"
                        class="h-12 px-3 align-middle first:pl-0 last:pr-0"
                        :class="column.class"
                    >
                        <slot :name="column.key" :row="row">{{ (row as Record<string, unknown>)[column.key] }}</slot>
                    </td>
                </tr>
                <tr v-if="rows.length === 0">
                    <td :colspan="columns.length" class="py-14 text-center text-muted">
                        <slot name="empty">{{ empty ?? t('Nothing here yet.') }}</slot>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

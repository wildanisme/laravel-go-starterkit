<script lang="ts">
import {
    BarChart3,
    Bell,
    Box,
    Calendar,
    Circle,
    CreditCard,
    Database,
    FileText,
    Folder,
    Globe,
    History,
    House,
    Image,
    KeyRound,
    Languages,
    LayoutDashboard,
    ListTree,
    Lock,
    Mail,
    Monitor,
    Package,
    PanelTop,
    Settings,
    ShieldCheck,
    ShoppingCart,
    Tag,
    Users,
    Wrench,
} from 'lucide-vue-next';

export const navIcons = {
    LayoutDashboard,
    ShieldCheck,
    Users,
    KeyRound,
    ListTree,
    Lock,
    History,
    Settings,
    Languages,
    FileText,
    Folder,
    BarChart3,
    Bell,
    Box,
    Calendar,
    CreditCard,
    Database,
    Globe,
    House,
    Image,
    Mail,
    Monitor,
    Package,
    PanelTop,
    ShoppingCart,
    Tag,
    Wrench,
};

export type NavIconName = keyof typeof navIcons;
</script>

<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{ name: string | null }>();

const icon = computed(() => (props.name && props.name in navIcons ? navIcons[props.name as NavIconName] : Circle));
</script>

<template>
    <component :is="icon" class="size-4 shrink-0" aria-hidden="true" />
</template>

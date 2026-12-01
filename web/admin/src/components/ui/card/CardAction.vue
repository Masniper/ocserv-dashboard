<script setup lang="ts">
import type { HTMLAttributes } from "vue";
import { cn } from "@/lib/utils";

const props = defineProps<{
  class?: HTMLAttributes["class"];
}>();
</script>

<template>
  <div
    data-slot="card-action"
    :class="
      cn(
        'self-start max-sm:mt-2 sm:col-start-2 sm:row-span-2 sm:row-start-1 sm:justify-self-end',
        props.class,
      )
    "
  >
    <slot />
  </div>
</template>

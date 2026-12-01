<script setup lang="ts">
import AppSidebar from "@/components/AppSidebar.vue";
import SiteHeader from "@/components/SiteHeader.vue";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
</script>

<template>
  <div class="flex flex-1 [--header-height:calc(--spacing(14))]">
    <SidebarProvider class="min-h-0! flex-1 flex-col">
      <SiteHeader />
      <div class="flex min-h-0 flex-1">
        <AppSidebar collapsible="icon" />
        <SidebarInset>
          <main class="flex flex-1 flex-col p-4 pb-14 lg:p-6 lg:pb-14">
            <slot />
          </main>
        </SidebarInset>
      </div>
    </SidebarProvider>
  </div>
</template>

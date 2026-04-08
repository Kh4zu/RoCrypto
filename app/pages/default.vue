<template>
  <div class="min-h-screen flex bg-gray-950 text-white">
    <!-- Mobile Overlay -->
    <div
      v-if="open"
      class="fixed inset-0 bg-black/50 z-40 lg:hidden"
      @click="open = false"
    />

    <!-- Sidebar -->
    <aside
      class="fixed lg:static inset-y-0 left-0 z-50 w-64 bg-white/5 border-r border-white/10 p-6 space-y-6
             transform transition-transform duration-300
             lg:translate-x-0"
      :class="open ? 'translate-x-0' : '-translate-x-full'"
    >
      <h1 class="text-xl font-bold">🚀 CryptoBot</h1>

      <nav class="space-y-3">
        <NuxtLink to="/" class="block hover:text-blue-400" @click="open = false">
          📊 Dashboard
        </NuxtLink>

        <NuxtLink to="/chart" class="block hover:text-blue-400" @click="open = false">
          📈 Chart
        </NuxtLink>

        <NuxtLink to="/signal" class="block hover:text-blue-400" @click="open = false">
          🤖 Signal Bot
        </NuxtLink>

        <NuxtLink to="/portfolio" class="block hover:text-blue-400" @click="open = false">
          💰 Portfolio
        </NuxtLink>

        <NuxtLink to="/settings" class="block hover:text-blue-400" @click="open = false">
          ⚙️ Settings
        </NuxtLink>
      </nav>
    </aside>

    <!-- Main Content -->
    <main class="flex-1 p-4 lg:p-8">
      <!-- Mobile Navbar -->
      <div class="flex items-center justify-between mb-4 lg:hidden">
        <button
          class="text-2xl"
          @click="open = true"
        >
          ☰
        </button>

        <h2 class="font-semibold">🚀 CryptoBot</h2>
      </div>

      <slot />
    </main>
  </div>
</template>

<script setup>
import { ref } from "vue";

const open = ref(false);
</script>

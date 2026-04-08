<template>
  <div
    class="min-h-screen w-screen flex bg-gradient-to-br from-gray-950 via-gray-900 to-black text-white overflow-x-hidden"
  >
    <!-- Sidebar -->
    <aside
      class="w-72 p-6 border-r border-white/10 bg-white/5 backdrop-blur-xl shadow-2xl"
    >
      <div class="mb-10">
        <h1 class="text-2xl font-extrabold tracking-wide text-blue-400">
          🚀 CryptoBot
        </h1>
        <p class="text-sm text-gray-400">Testnet Trading Dashboard</p>
      </div>

      <nav class="space-y-3">
        <NuxtLink to="/" class="nav-link">📊 Dashboard</NuxtLink>
        <NuxtLink to="/chart" class="nav-link">📈 Chart</NuxtLink>
        <NuxtLink to="/signal" class="nav-link">🤖 Signal & Portofolio </NuxtLink>
        <NuxtLink to="/journal" class="nav-link">📓 Journal</NuxtLink>
        <NuxtLink to="/settings" class="nav-link">⚙️ Settings</NuxtLink>
      </nav>

      <div class="mt-12 text-xs text-gray-500">g
        © 2026 CryptoBot <br />
        Binance Futures Testnet
      </div>
    </aside>

    <!-- Main -->
    <main class="flex-1 p-6 flex flex-col justify-start overflow-x-hidden">
      <NuxtPage />
    </main>
  </div>
</template>

<style scoped>
.nav-link {
  display: block;
  padding: 12px 16px;
  border-radius: 14px;
  font-size: 15px;
  font-weight: 500;
  color: rgb(209 213 219);
  transition: all 0.25s ease;
}
.nav-link:hover {
  background: rgba(59, 130, 246, 0.15);
  color: rgb(96 165 250);
  transform: translateX(6px);
}
.router-link-active {
  background: rgba(59, 130, 246, 0.25);
  color: rgb(96 165 250);
  font-weight: 700;
}
</style>

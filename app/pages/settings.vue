<template>
  <div>
    <h2 class="text-2xl font-bold mb-6">⚙️ Bot Settings</h2>

    <div class="bg-white/5 p-6 rounded-2xl border border-white/10 space-y-4">
      <div>
        <label class="block text-gray-400 mb-1">Symbol</label>
        <select
          v-model="symbol"
          class="w-full p-3 rounded-xl bg-black border border-white/10"
        >
          <option>BTCUSDT</option>
          <option>ETHUSDT</option>
          <option>PEPEUSDT</option>
        </select>
      </div>

      <div>
        <label class="block text-gray-400 mb-1">Interval</label>
        <select
          v-model="interval"
          class="w-full p-3 rounded-xl bg-black border border-white/10"
        >
          <option>1m</option>
          <option>5m</option>
          <option>15m</option>
          <option>1h</option>
        </select>
      </div>

      <button
        @click="saveSettings"
        class="px-5 py-2 bg-blue-600 rounded-xl hover:bg-blue-500"
      >
        Save Settings
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";

const symbol = ref("BTCUSDT");
const interval = ref("1m");

onMounted(() => {
  symbol.value = localStorage.getItem("symbol") || "BTCUSDT";
  interval.value = localStorage.getItem("interval") || "1m";
});

function saveSettings() {
  localStorage.setItem("symbol", symbol.value);
  localStorage.setItem("interval", interval.value);
  alert("Settings saved!");
}
</script>
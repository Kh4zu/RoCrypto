<template>
  <div>
    <h2 class="text-2xl font-bold mb-6">⚙️ Bot Control</h2>

    <div class="bg-white/5 p-6 rounded-2xl border border-white/10 space-y-6">

      <!-- STATUS -->
      <div class="flex items-center justify-between">
        <div>
          <p class="text-gray-400 text-sm">Bot Status</p>
          <p class="font-bold" :class="isRunning ? 'text-green-400' : 'text-red-400'">
            {{ isRunning ? "RUNNING" : "STOPPED" }}
          </p>
        </div>

        <button
          @click="toggleBot"
          :class="isRunning ? 'bg-red-600' : 'bg-green-600'"
          class="px-5 py-2 rounded-xl"
        >
          {{ isRunning ? "Stop" : "Start" }}
        </button>
      </div>

      <!-- SETTINGS -->
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="label">Symbol</label>
          <select v-model="symbol" class="input">
            <option>BTCUSDT</option>
            <option>ETHUSDT</option>
            <option>PEPEUSDT</option>
          </select>
        </div>

        <div>
          <label class="label">Interval</label>
          <select v-model="interval" class="input">
            <option>1m</option>
            <option>5m</option>
            <option>15m</option>
            <option>1h</option>
          </select>
        </div>

        <div>
          <label class="label">Strategy</label>
          <select v-model="strategy" class="input">
            <option value="scalping">Scalping</option>
            <option value="ema">EMA Cross</option>
            <option value="rsi">RSI</option>
          </select>
        </div>

        <div>
          <label class="label">Lot Size ($)</label>
          <input v-model.number="lotSize" type="number" class="input" />
        </div>
      </div>

      <!-- SLIDER -->
      <div>
        <label>Stop Loss: {{ stopLoss }}%</label>
        <input type="range" min="0.5" max="10" step="0.5" v-model.number="stopLoss"/>
      </div>

      <div>
        <label>Take Profit: {{ takeProfit }}%</label>
        <input type="range" min="1" max="20" step="0.5" v-model.number="takeProfit"/>
      </div>

      <!-- INFO -->
      <div>
        Risk: ${{ riskPerTrade.toFixed(2) }} |
        Profit: ${{ potentialProfit.toFixed(2) }}
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from "vue";

const symbol = ref("BTCUSDT");
const interval = ref("1m");
const strategy = ref("scalping");

const lotSize = ref(100);
const stopLoss = ref(2);
const takeProfit = ref(4);

const isRunning = ref(false);

/* =============================
COMPUTED
============================= */
const riskPerTrade = computed(() => (lotSize.value * stopLoss.value) / 100);
const potentialProfit = computed(() => (lotSize.value * takeProfit.value) / 100);

/* =============================
SAVE + EMIT
============================= */
watch(
  [symbol, interval, strategy, lotSize, stopLoss, takeProfit],
  () => {
    const settings = {
      symbol: symbol.value,
      interval: interval.value,
      strategy: strategy.value,
      lotSize: lotSize.value,
      stopLoss: stopLoss.value,
      takeProfit: takeProfit.value,
    };

    localStorage.setItem("botSettings", JSON.stringify(settings));

    // 🔥 realtime kirim ke index
    window.dispatchEvent(
      new CustomEvent("bot:settings", { detail: settings })
    );
  },
  { deep: true }
);

/* =============================
LOAD
============================= */
onMounted(() => {
  const saved = JSON.parse(localStorage.getItem("botSettings"));
  if (saved) {
    symbol.value = saved.symbol;
    interval.value = saved.interval;
    strategy.value = saved.strategy;
    lotSize.value = saved.lotSize;
    stopLoss.value = saved.stopLoss;
    takeProfit.value = saved.takeProfit;
  }

  isRunning.value = localStorage.getItem("botRunning") === "true";
});

/* =============================
ACTION
============================= */
function toggleBot() {
  isRunning.value = !isRunning.value;

  localStorage.setItem("botRunning", isRunning.value);

  window.dispatchEvent(new Event(isRunning.value ? "bot:start" : "bot:stop"));
}
</script>
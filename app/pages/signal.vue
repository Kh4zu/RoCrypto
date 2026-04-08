<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from "vue";
import Chart from "chart.js/auto";

/* ==============================
   STATE
============================== */
const candles = ref([]);
const loading = ref(true);
const errorMsg = ref("");

const leverage = 10;
const balance = ref(10000);
const position = ref(null);
const equityHistory = ref([]);

let ws = null;
let heartbeat = null;
let reconnectTimer = null;

let pnlChart;
let pieChart;

let lastTradeTime = 0;

/* ==============================
   LOAD STATE
============================== */
function loadState() {
  const saved = localStorage.getItem("tradingApp");
  if (!saved) return;

  try {
    const data = JSON.parse(saved);

    balance.value = data.balance ?? 10000;

    position.value =
      data.position && data.position.entry ? data.position : null;

    candles.value = data.candles ?? [];
    equityHistory.value = data.equityHistory ?? [];

  } catch (err) {
    console.warn("Load state error:", err);
  }
}

/* ==============================
   LIFECYCLE
============================== */
onMounted(() => {
  loadState();
  connectWS();
  setTimeout(createCharts, 500);
});

onUnmounted(() => cleanup());

function cleanup() {
  if (heartbeat) clearInterval(heartbeat);
  if (reconnectTimer) clearTimeout(reconnectTimer);
  if (ws) ws.close();
}

/* ==============================
   WEBSOCKET
============================== */
function connectWS() {
  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = () => {
    loading.value = false;
    errorMsg.value = "";

    heartbeat = setInterval(() => {
      if (ws.readyState === WebSocket.OPEN) ws.send("ping");
    }, 10000);
  };

  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data);
      if (!data?.k) return;

      const candle = {
        openTime: data.k.t,
        open: +data.k.o,
        high: +data.k.h,
        low: +data.k.l,
        close: +data.k.c,
      };

      candles.value.push(candle);

      if (candles.value.length > 300) candles.value.shift();

    } catch (err) {
      console.warn("WS parse error:", err);
    }
  };

  ws.onerror = () => (errorMsg.value = "WebSocket Error");

  ws.onclose = () => {
    reconnectTimer = setTimeout(connectWS, 3000);
  };
}

/* ==============================
   PRICE
============================== */
const lastPrice = computed(() => {
  if (!candles.value.length) return 0;
  return candles.value.at(-1).close;
});

/* ==============================
   SIGNAL
============================== */
const liveSignal = computed(() => {

  if (candles.value.length < 25) {
    return { signal: "WAIT", reason: "Collecting...", confidence: 0 };
  }

  const ma5 = candles.value.slice(-5).reduce((a, b) => a + b.close, 0) / 5;
  const ma20 = candles.value.slice(-20).reduce((a, b) => a + b.close, 0) / 20;

  let signal = "HOLD";
  let reason = "Sideways";

  if (ma5 > ma20 * 1.002) {
    signal = "BUY";
    reason = "MA5 > MA20";
  } else if (ma5 < ma20 * 0.998) {
    signal = "SELL";
    reason = "MA5 < MA20";
  }

  const confidence = Math.min(
    95,
    Math.abs(((ma5 - ma20) / ma20) * 100) * 12
  );

  return { signal, reason, confidence: Number(confidence.toFixed(0)) };
});

/* ==============================
   PORTFOLIO
============================== */
function openPosition(side) {
  if (!lastPrice.value) return;

  position.value = {
    symbol: "BTCUSDT",
    side,
    entry: lastPrice.value,
    qty: (balance.value * leverage) / lastPrice.value,
  };
}

function closePosition() {
  if (!position.value) return;

  balance.value += unrealizedPnl.value;
  position.value = null;
}

const unrealizedPnl = computed(() => {
  if (!position.value) return 0;

  const diff =
    position.value.side === "BUY"
      ? lastPrice.value - position.value.entry
      : position.value.entry - lastPrice.value;

  return diff * position.value.qty;
});

const equity = computed(() => {
  return balance.value + unrealizedPnl.value;
});

const roe = computed(() => {
  if (!position.value) return 0;
  return ((unrealizedPnl.value / balance.value) * 100).toFixed(2);
});

const marginUsed = computed(() => {
  if (!position.value) return 0;
  return balance.value;
});

/* ==============================
   AUTO TRADING 🔥
============================== */
watch(liveSignal, (sig) => {

  if (!lastPrice.value) return;

  if (sig.signal === "WAIT" || sig.signal === "HOLD") return;

  if (sig.confidence < 20) return;

  const now = Date.now();
  if (now - lastTradeTime < 5000) return; // cooldown 5 detik

  lastTradeTime = now;

  if (!position.value) {
    openPosition(sig.signal);
    return;
  }

  if (position.value.side === sig.signal) return;

  closePosition();
  openPosition(sig.signal);

});

/* ==============================
   CHART
============================== */
function createCharts() {

  const ctx1 = document.getElementById("pnlChart");

  pnlChart = new Chart(ctx1, {
    type: "line",
    data: {
      labels: [],
      datasets: [
        {
          label: "Equity",
          data: [],
          borderColor: "#16c784",
        },
      ],
    },
  });

  const ctx2 = document.getElementById("pieChart");

  pieChart = new Chart(ctx2, {
    type: "doughnut",
    data: {
      labels: ["Margin Used", "Free Balance"],
      datasets: [
        {
          data: [0, balance.value],
          backgroundColor: ["#f6465d", "#16c784"],
        },
      ],
    },
  });

  // restore chart
  equityHistory.value.forEach((val) => {
    pnlChart.data.labels.push("");
    pnlChart.data.datasets[0].data.push(val);
  });

  pnlChart.update();
}

/* ==============================
   SAVE STATE
============================== */
watch(
  [balance, position, candles, equityHistory],
  () => {
    localStorage.setItem(
      "tradingApp",
      JSON.stringify({
        balance: balance.value,
        position: position.value,
        candles: candles.value,
        equityHistory: equityHistory.value,
      })
    );
  },
  { deep: true }
);

/* ==============================
   UPDATE CHART
============================== */
watch(equity, (val) => {

  equityHistory.value.push(val);

  if (pnlChart) {
    pnlChart.data.labels.push("");
    pnlChart.data.datasets[0].data.push(val);
    pnlChart.update();
  }
});

watch(position, () => {

  if (!pieChart) return;

  if (!position.value) {
    pieChart.data.datasets[0].data = [0, balance.value];
  } else {
    pieChart.data.datasets[0].data = [
      marginUsed.value,
      balance.value - marginUsed.value,
    ];
  }

  pieChart.update();
});
</script>

<template>

<div class="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-black text-white">

<!-- HEADER -->
<header class="sticky top-0 backdrop-blur-xl bg-white/5 border-b border-white/10">
<div class="max-w-7xl mx-auto px-4 sm:px-6 py-4">
<h1 class="text-xl sm:text-2xl font-bold">🚀 Crypto Live Signal</h1>
<p class="text-xs sm:text-sm text-gray-400">
Realtime BUY / SELL / HOLD Indicator
</p>
</div>
</header>

<main class="max-w-6xl mx-auto px-4 sm:px-6 py-8 sm:py-12 space-y-10">

<!-- PRICE -->
<div class="text-center">
<h3 class="text-gray-400 text-sm">Last Price</h3>

<p class="text-3xl sm:text-5xl font-extrabold text-blue-400 mt-2">
{{ lastPrice.toFixed(2) }}
</p>
</div>

<!-- SIGNAL -->
<div class="bg-white/5 border border-white/10 rounded-3xl p-6 sm:p-10 shadow-xl
flex flex-col sm:flex-row sm:justify-between gap-6">

<div>

<h3 class="text-gray-400 text-xs sm:text-sm">
Realtime Trading Signal
</h3>

<div
class="text-4xl sm:text-6xl font-black mt-3"
:class="liveSignal.signal === 'BUY'
? 'text-green-400'
: liveSignal.signal === 'SELL'
? 'text-red-400'
: 'text-yellow-400'"
>
{{ liveSignal.signal }}
</div>

<p class="text-gray-400 mt-2 text-sm">
{{ liveSignal.reason }}
</p>

</div>

<div class="text-center sm:text-right">
<p class="text-gray-400 text-xs sm:text-sm">Confidence</p>

<p class="text-3xl sm:text-5xl font-bold text-blue-400">
{{ liveSignal.confidence }}%
</p>

</div>

</div>

<!-- PORTFOLIO -->
<h2 class="text-2xl sm:text-3xl font-bold">📊 Portfolio</h2>

<div class="grid grid-cols-2 md:grid-cols-4 gap-4 sm:gap-6">

<div class="bg-white/5 p-4 sm:p-6 rounded-xl text-center">
<p class="text-sm text-gray-400">Balance</p>
<h2 class="text-lg sm:text-xl font-bold">{{ balance.toFixed(2) }}</h2>
</div>

<div class="bg-white/5 p-4 sm:p-6 rounded-xl text-center">
<p class="text-sm text-gray-400">Equity</p>
<h2 class="text-lg sm:text-xl font-bold">{{ equity.toFixed(2) }}</h2>
</div>

<div class="bg-white/5 p-4 sm:p-6 rounded-xl text-center">
<p class="text-sm text-gray-400">PnL</p>
<h2 class="text-lg sm:text-xl font-bold">{{ unrealizedPnl.toFixed(2) }}</h2>
</div>

<div class="bg-white/5 p-4 sm:p-6 rounded-xl text-center">
<p class="text-sm text-gray-400">ROE</p>
<h2 class="text-lg sm:text-xl font-bold">{{ roe }}%</h2>
</div>

</div>

<!-- CHART -->
<div class="grid md:grid-cols-2 gap-6 sm:gap-10">

<div class="bg-white/5 p-4 sm:p-6 rounded-2xl">
<h3 class="mb-4 font-semibold">Equity Growth</h3>
<canvas id="pnlChart"></canvas>
</div>

<div class="bg-white/5 p-4 sm:p-6 rounded-2xl">
<h3 class="mb-4 font-semibold">Margin Allocation</h3>
<canvas id="pieChart"></canvas>
</div>

</div>

<!-- POSITION TABLE -->
<div class="bg-white/5 rounded-2xl overflow-x-auto">

<table class="w-full text-xs sm:text-sm">

<thead class="bg-white/10">
<tr>
<th class="p-3">Symbol</th>
<th class="p-3">Side</th>
<th class="p-3">Entry</th>
<th class="p-3">Price</th>
<th class="p-3">Qty</th>
<th class="p-3">PnL</th>
<th class="p-3">ROE</th>
<th class="p-3">Action</th>
</tr>
</thead>

<tbody>

<tr v-if="position">

<td class="p-3 text-center">{{ position.symbol }}</td>
<td class="p-3 text-center">{{ position.side }}</td>
<td class="p-3 text-center">{{ position.entry.toFixed(2) }}</td>
<td class="p-3 text-center">{{ lastPrice.toFixed(2) }}</td>
<td class="p-3 text-center">{{ position.qty.toFixed(4) }}</td>
<td class="p-3 text-center">{{ unrealizedPnl.toFixed(2) }}</td>
<td class="p-3 text-center">{{ roe }}%</td>

<td class="p-3 text-center">

<button
@click="closePosition"
class="bg-red-600 hover:bg-red-700 px-3 py-1 rounded-lg text-xs sm:text-sm"
>
Close
</button>

</td>

</tr>

<tr v-else>
<td colspan="8" class="p-6 text-center text-gray-400">
No Open Position
</td>
</tr>

</tbody>

</table>

</div>

<!-- TRADE BUTTON -->
<div class="flex flex-col sm:flex-row gap-4">

<button
@click="openPosition('BUY')"
class="bg-green-600 hover:bg-green-700 px-4 py-2 rounded-xl w-full sm:w-auto"
>
Open BUY
</button>

<button
@click="openPosition('SELL')"
class="bg-red-600 hover:bg-red-700 px-4 py-2 rounded-xl w-full sm:w-auto"
>
Open SELL
</button>

</div>

<!-- STATUS -->

<div v-if="loading" class="text-center text-gray-400">
⏳ Waiting for realtime candle...
</div>

<div v-if="errorMsg" class="text-center text-red-400">
⚠ {{ errorMsg }}
</div>

</main>

<footer class="text-center text-gray-500 py-6 border-t border-white/10 text-xs sm:text-sm">
Crypto Live Signal © 2026
</footer>

</div>

</template>
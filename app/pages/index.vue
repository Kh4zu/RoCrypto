<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from "vue";

/* =============================
STATE
============================= */
const candles = ref([]);
const bufferCandles = ref([]);
const loading = ref(true);
const errorMsg = ref("");

const selectedInterval = ref(1);
let displayTimer = null;

let ws = null;
let heartbeat = null;
let reconnectTimer = null;

/* =============================
HELPER
============================= */
function isValidCandle(c) {
  return (
    c &&
    !isNaN(c.open) &&
    !isNaN(c.high) &&
    !isNaN(c.low) &&
    !isNaN(c.close) &&
    !isNaN(c.volume)
  );
}

/* =============================
AUTO SAVE
============================= */
watch(candles, (val) => {
  localStorage.setItem("candles", JSON.stringify(val));
}, { deep: true });

watch(bufferCandles, (val) => {
  localStorage.setItem("bufferCandles", JSON.stringify(val));
}, { deep: true });

/* =============================
LIFECYCLE
============================= */
onMounted(() => {

  // 🔥 load + clean data lama
  const savedCandles = localStorage.getItem("candles");
  if (savedCandles) {
    candles.value = JSON.parse(savedCandles).filter(isValidCandle);
  }

  const savedBuffer = localStorage.getItem("bufferCandles");
  if (savedBuffer) {
    bufferCandles.value = JSON.parse(savedBuffer).filter(isValidCandle);
  }

  connectWS();
  startDisplayInterval();
});

onUnmounted(() => cleanup());

/* =============================
CLEANUP
============================= */
function cleanup() {
  if (heartbeat) clearInterval(heartbeat);
  if (displayTimer) clearTimeout(displayTimer);
  if (reconnectTimer) clearTimeout(reconnectTimer);
  if (ws) ws.close();
}

/* =============================
INTERVAL CHANGE
============================= */
function changeInterval(sec) {
  selectedInterval.value = sec;
  bufferCandles.value = [];
  startDisplayInterval();
}

/* =============================
INTERVAL AGGREGATION (FIXED)
============================= */
function startDisplayInterval() {

  if (displayTimer) clearTimeout(displayTimer);

  function run() {

    const list = bufferCandles.value.filter(isValidCandle);

    if (!list.length) {
      scheduleNext();
      return;
    }

    const intervalMs = selectedInterval.value * 1000;

    const candle = {
      openTime: new Date(
        Math.floor(Date.now() / intervalMs) * intervalMs
      ).toLocaleString("id-ID"),

      open: list[0].open,
      high: Math.max(...list.map(c => c.high)),
      low: Math.min(...list.map(c => c.low)),
      close: list[list.length - 1].close,
      volume: list.reduce((sum, c) => sum + c.volume, 0),
    };

    if (!isValidCandle(candle)) {
      scheduleNext();
      return;
    }

    candles.value.push(candle);

    if (candles.value.length > 100) {
      candles.value.shift();
    }

    bufferCandles.value = [];

    scheduleNext();
  }

  function scheduleNext() {

    const now = new Date();
    const intervalMs = selectedInterval.value * 1000;

    const nextTime =
      Math.floor(now.getTime() / intervalMs) * intervalMs + intervalMs;

    const delay = nextTime - now.getTime();

    displayTimer = setTimeout(run, delay);
  }

  scheduleNext();
}

/* =============================
WEBSOCKET (FIX NaN)
============================= */
function connectWS() {

  if (ws) ws.close();

  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = () => {
    loading.value = false;
    errorMsg.value = "";

    if (heartbeat) clearInterval(heartbeat);

    heartbeat = setInterval(() => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send("ping");
      }
    }, 10000);
  };

  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data);
      if (!data?.k) return;

      const o = Number(data.k.o);
      const h = Number(data.k.h);
      const l = Number(data.k.l);
      const c = Number(data.k.c);
      const v = Number(data.k.v);

      // 🔥 skip kalau invalid
      if ([o, h, l, c, v].some(isNaN)) return;

      const candle = {
        openTime: new Date(data.k.t).toLocaleString("id-ID"),
        open: o,
        high: h,
        low: l,
        close: c,
        volume: v,
      };

      bufferCandles.value.push(candle);

      if (bufferCandles.value.length > 1000) {
        bufferCandles.value.shift();
      }

    } catch (err) {
      console.warn("WS parse error", err);
    }
  };

  ws.onerror = () => {
    errorMsg.value = "WebSocket Error";
  };

  ws.onclose = () => {
    reconnectTimer = setTimeout(connectWS, 3000);
  };
}

/* =============================
RESET
============================= */
function loadCandles() {
  candles.value = [];
  bufferCandles.value = [];
  localStorage.removeItem("candles");
  localStorage.removeItem("bufferCandles");
}

/* =============================
COMPUTED (SAFE)
============================= */
const lastPrice = computed(() => {
  if (!candles.value.length) return "-";
  return Number(candles.value.at(-1).close).toFixed(2);
});

const highestPrice = computed(() => {
  if (!candles.value.length) return "-";
  return Math.max(...candles.value.map(c => c.high)).toFixed(2);
});

const lowestPrice = computed(() => {
  if (!candles.value.length) return "-";
  return Math.min(...candles.value.map(c => c.low)).toFixed(2);
});
</script>

  <template>

<div class="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-black text-white">

<!-- HEADER -->

<header class="sticky top-0 z-50 backdrop-blur-xl bg-white/5 border-b border-white/10">

<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex flex-col md:flex-row md:justify-between md:items-center gap-4">

<div>

<h1 class="text-xl sm:text-2xl font-bold">
🚀 Crypto Bot Dashboard
</h1>

<p class="text-xs sm:text-sm text-gray-400">
Binance Testnet Candle Monitor
</p>

</div>

<div class="flex flex-wrap items-center gap-3">

<!-- INTERVAL -->

<div class="flex flex-wrap border border-white/20 rounded-xl overflow-hidden bg-white/5 shadow-lg">

<button
v-for="sec in [1,60,300,600]"
:key="sec"
@click="changeInterval(sec)"
:class="[
'px-3 sm:px-4 py-2 text-xs sm:text-sm font-semibold transition-all duration-200',
selectedInterval === sec
? 'bg-yellow-500 text-black shadow-lg scale-105'
: 'text-gray-300 hover:bg-white/10'
]"
>

{{ sec < 60 ? sec + 's' : sec/60 + 'm' }}

</button>

</div>

<button
@click="loadCandles"
class="px-4 py-2 text-sm rounded-xl bg-blue-600 hover:bg-blue-500 transition shadow-lg border border-blue-400/40"
>

🔄 Refresh

</button>

</div>

</div>

</header>

<!-- MAIN -->

<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-10 space-y-10">

<!-- CARDS -->

<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">

<div class="p-6 rounded-2xl bg-white/5 border border-white/10 shadow-xl">

<h3 class="text-gray-400 text-sm">
Harga Terakhir
</h3>

<p class="text-2xl sm:text-3xl font-bold text-blue-400 mt-2">
{{ lastPrice }}
</p>

</div>

<div class="p-6 rounded-2xl bg-white/5 border border-white/10 shadow-xl">

<h3 class="text-gray-400 text-sm">
Harga Tertinggi
</h3>

<p class="text-2xl sm:text-3xl font-bold text-green-400 mt-2">
{{ highestPrice }}
</p>

</div>

<div class="p-6 rounded-2xl bg-white/5 border border-white/10 shadow-xl">

<h3 class="text-gray-400 text-sm">
Harga Terendah
</h3>

<p class="text-2xl sm:text-3xl font-bold text-red-400 mt-2">
{{ lowestPrice }}
</p>

</div>

</div>

<!-- TABLE -->

<div
v-if="!loading && candles.length"
class="rounded-2xl bg-white/5 border border-white/10 shadow-xl overflow-x-auto"
>

<table class="w-full min-w-[700px] text-sm">

<thead class="bg-white/10 text-gray-300">

<tr>

<th class="p-3 text-left">
Open Time
</th>

<th class="p-3 text-center">
Open
</th>

<th class="p-3 text-center">
High
</th>

<th class="p-3 text-center">
Low
</th>

<th class="p-3 text-center">
Close
</th>

<th class="p-3 text-center">
Volume
</th>

</tr>

</thead>

<tbody>

<tr
v-for="(c, i) in [...candles].reverse()"
:key="i"
class="border-b border-white/5 hover:bg-white/10 transition"
>

<td class="p-3 text-gray-300">
{{ c.openTime }}
</td>

<td class="p-3 text-center">
{{ c.open.toFixed(2) }}
</td>

<td class="p-3 text-center text-green-400 font-semibold">
{{ c.high.toFixed(2) }}
</td>

<td class="p-3 text-center text-red-400 font-semibold">
{{ c.low.toFixed(2) }}
</td>

<td class="p-3 text-center text-blue-300 font-bold">
{{ c.close.toFixed(2) }}
</td>

<td class="p-3 text-center">
{{ c.volume.toFixed(4) }}
</td>

</tr>

</tbody>

</table>

</div>

</main>

</div>

</template> 
<script setup>
import { ref, onMounted, onUnmounted, watch, computed } from "vue";


const MAX_DATA = 100;

/* =============================
STATE
============================= */

const candles = ref([]);
const buffer = ref([]);
const selectedInterval = ref(5);

const loading = ref(true);
const errorMsg = ref("");
watch(candles, (val) => {
  localStorage.setItem("candles", JSON.stringify(val));
}, { deep: true });

watch(buffer, (val) => {
  localStorage.setItem("buffer", JSON.stringify(val));
}, { deep: true });

let ws = null;
let displayTimer = null;
let reconnectTimer = null;

/* =============================
LIFECYCLE
============================= */

onMounted(() => {

  // ambil candles
  const saved = localStorage.getItem("candles");
  if (saved) {
    candles.value = JSON.parse(saved);
  }

  // ambil buffer juga
  const savedBuffer = localStorage.getItem("buffer");
  if (savedBuffer) {
    buffer.value = JSON.parse(savedBuffer);
  }

  loading.value = false;

  connectWS();
  startInterval();
});

onUnmounted(() => {
  cleanup();
});

/* =============================
CLEANUP
============================= */

function cleanup() {
  if (ws) ws.close();
  if (displayTimer) clearInterval(displayTimer);
  if (reconnectTimer) clearTimeout(reconnectTimer);
}

/* =============================
INTERVAL FILTER
============================= */

function startInterval() {

  if (displayTimer) clearInterval(displayTimer);

  displayTimer = setInterval(() => {

    if (buffer.value.length) {

      const combined = [...candles.value, ...buffer.value];

      candles.value = combined.slice(-MAX_DATA);

      // 🔥 SIMPAN KE LOCAL STORAGE
      localStorage.setItem("candles", JSON.stringify(candles.value));

      buffer.value = [];
    }

  }, selectedInterval.value * 1000);
}

/* =============================
WEBSOCKET
============================= */

function connectWS() {

  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = () => {
    loading.value = false;
    errorMsg.value = "";
  };

  ws.onmessage = (e) => {

    try {

      const data = JSON.parse(e.data);
      if (!data?.k) return;

      const candle = {
        time: new Date(data.k.t).toLocaleTimeString("id-ID", {
          hour: "2-digit",
          minute: "2-digit",
        }),
        close: Number(data.k.c),
      };

      buffer.value.push(candle);

      if (buffer.value.length > MAX_DATA) {
        buffer.value.shift();
      }

    } catch (err) {
      console.warn("Parse error:", err);
    }
  };

  ws.onerror = () => {
    errorMsg.value = "WebSocket error";
  };

  ws.onclose = () => {
    reconnectTimer = setTimeout(connectWS, 3000);
  };
}

/* =============================
RESET (OPSIONAL)
============================= */

function resetData() {
  candles.value = [];
  buffer.value = [];
  localStorage.removeItem("candles");
}

/* =============================
COMPUTED
============================= */

// PATH CHART
const linePath = computed(() => {
  if (!candles.value.length) return "";

  const width = 1000;
  const height = 200;

  const closes = candles.value.map(c => c.close);
  const min = Math.min(...closes);
  const max = Math.max(...closes);
  const range = max - min || 1;

  const points = candles.value.map((c, i) => {
    const x = candles.value.length === 1
      ? width / 2
      : (i / (candles.value.length - 1)) * width;

    const y = height - ((c.close - min) / range) * height;

    return { x, y };
  });

  let d = `M ${points[0].x} ${points[0].y}`;
  for (let i = 1; i < points.length; i++) {
    d += ` L ${points[i].x} ${points[i].y}`;
  }

  return d;
});

// LAST PRICE
const latestPrice = computed(() => {
  if (!candles.value.length) return 0;
  return candles.value[candles.value.length - 1].close;
});

// PRICE SCALE
const priceLevels = computed(() => {
  if (!candles.value.length) return [];

  const closes = candles.value.map(c => c.close);
  const min = Math.min(...closes);
  const max = Math.max(...closes);

  return [max, (max + min) / 2, min];
});
</script>

<template>

<div class="w-full max-w-7xl mx-auto px-4 space-y-8">

<!-- CHART -->
<section class="bg-white/5 border border-white/10 p-4 rounded-xl">

<h2 class="text-xl font-bold mb-2">📈 Price Chart</h2>

<div class="flex justify-between items-center mb-2">

<div class="text-green-400 font-semibold">
  Last Price: {{ latestPrice.toFixed(2) }}
</div>

<button
@click="resetData"
class="px-3 py-1 text-sm bg-red-600 hover:bg-red-500 rounded"
>
Reset
</button>

</div>

<div v-if="loading" class="text-gray-400 text-center py-10">
  Connecting...
</div>

<div v-else>

<svg viewBox="0 0 1000 200" class="w-full h-64">

  <!-- GRID -->
  <line x1="0" y1="50" x2="1000" y2="50" stroke="#ffffff22"/>
  <line x1="0" y1="100" x2="1000" y2="100" stroke="#ffffff22"/>
  <line x1="0" y1="150" x2="1000" y2="150" stroke="#ffffff22"/>

  <!-- PRICE LABEL -->
  <text x="5" y="15" fill="#aaa" font-size="10">
    {{ priceLevels[0]?.toFixed(2) }}
  </text>
  <text x="5" y="105" fill="#aaa" font-size="10">
    {{ priceLevels[1]?.toFixed(2) }}
  </text>
  <text x="5" y="195" fill="#aaa" font-size="10">
    {{ priceLevels[2]?.toFixed(2) }}
  </text>

  <!-- LINE -->
  <path
    :d="linePath"
    fill="none"
    stroke="#3b82f6"
    stroke-width="3"
  />

  <!-- POINTS -->
  <circle
    v-for="(c, i) in candles"
    :key="i"
    :cx="(i / (candles.length - 1)) * 1000"
    :cy="200 - ((c.close - Math.min(...candles.map(x=>x.close))) / (Math.max(...candles.map(x=>x.close)) - Math.min(...candles.map(x=>x.close)) || 1)) * 200"
    r="2"
    fill="#3b82f6"
  />

  <!-- LAST PRICE -->
  <text
    v-if="candles.length"
    :x="1000"
    :y="200 - ((candles[candles.length - 1].close - Math.min(...candles.map(x=>x.close))) / (Math.max(...candles.map(x=>x.close)) - Math.min(...candles.map(x=>x.close)) || 1)) * 200"
    fill="#22c55e"
    font-size="12"
    text-anchor="end"
  >
    {{ candles[candles.length - 1].close.toFixed(2) }}
  </text>

</svg>

</div>

</section>

<!-- TABLE -->
<section class="bg-white/5 border border-white/10 p-4 rounded-xl">

<h2 class="text-xl font-bold mb-4">📊 Data</h2>

<table class="w-full text-sm">
<thead>
<tr class="text-gray-400">
<th>#</th>
<th>Time</th>
<th class="text-right">Close</th>
</tr>
</thead>

<tbody>
<tr v-for="(c, i) in candles" :key="i">
<td>{{ i + 1 }}</td>
<td>{{ c.time }}</td>
<td class="text-right">{{ c.close.toFixed(2) }}</td>
</tr>
</tbody>

</table>

</section>

</div>

</template>
<script setup>
import { ref, computed, onMounted, watch } from "vue";

// ==============================
// STATE
// ==============================
const journals = ref([]);
const form = ref({
  date: "",
  symbol: "BTCUSDT",
  side: "BUY",
  entry: "",
  exit: "",
  note: "",
  emotion: "Neutral",
});

// ==============================
// LOAD & SAVE LOCAL STORAGE
// ==============================
onMounted(() => {
  const saved = localStorage.getItem("journals");
  if (saved) journals.value = JSON.parse(saved);
});

watch(journals, (val) => {
  localStorage.setItem("journals", JSON.stringify(val));
}, { deep: true });

// ==============================
// ADD JOURNAL
// ==============================
function addJournal() {
  if (!form.value.entry || !form.value.exit) return;

  const pnl =
    form.value.side === "BUY"
      ? form.value.exit - form.value.entry
      : form.value.entry - form.value.exit;

  journals.value.unshift({
    ...form.value,
    pnl,
  });

  // reset form
  form.value = {
    date: "",
    symbol: "BTCUSDT",
    side: "BUY",
    entry: "",
    exit: "",
    note: "",
    emotion: "Neutral",
  };
}

// ==============================
// DELETE
// ==============================
function deleteJournal(i) {
  journals.value.splice(i, 1);
}

// ==============================
// STATS
// ==============================
const totalTrade = computed(() => journals.value.length);

const winRate = computed(() => {
  if (!journals.value.length) return 0;
  const win = journals.value.filter(j => j.pnl > 0).length;
  return ((win / journals.value.length) * 100).toFixed(1);
});

const totalPnl = computed(() =>
  journals.value.reduce((acc, j) => acc + j.pnl, 0)
);
</script>

<template>
  <div class="space-y-10">
    <h2 class="text-3xl font-bold">📓 Trading Journal</h2>

    <!-- STATS -->
    <div class="grid md:grid-cols-3 gap-6">
      <Card title="Total Trade" :value="totalTrade" />
      <Card title="Win Rate (%)" :value="winRate" />
      <Card title="Total PnL" :value="totalPnl" />
    </div>

    <!-- FORM -->
    <div class="bg-white/5 p-6 rounded-2xl space-y-4">
      <h3 class="font-semibold">Add Journal</h3>

      <div class="grid md:grid-cols-3 gap-4">
        <input v-model="form.date" type="date" class="input" />

        <select v-model="form.side" class="input">
          <option>BUY</option>
          <option>SELL</option>
        </select>

        <select v-model="form.emotion" class="input">
          <option>Confident</option>
          <option>Fear</option>
          <option>Greedy</option>
          <option>Neutral</option>
        </select>

        <input v-model.number="form.entry" placeholder="Entry Price" class="input" />
        <input v-model.number="form.exit" placeholder="Exit Price" class="input" />
        <input v-model="form.symbol" placeholder="Symbol" class="input" />
      </div>

      <textarea
        v-model="form.note"
        placeholder="Reason / Strategy..."
        class="input w-full"
      ></textarea>

      <button @click="addJournal" class="bg-green-600 px-4 py-2 rounded-xl">
        Save Journal
      </button>
    </div>

    <!-- TABLE -->
    <div class="bg-white/5 rounded-2xl overflow-hidden">
      <table class="w-full text-sm">
        <thead class="bg-white/10">
          <tr>
            <th class="p-3">Date</th>
            <th class="p-3">Symbol</th>
            <th class="p-3">Side</th>
            <th class="p-3">Entry</th>
            <th class="p-3">Exit</th>
            <th class="p-3">PnL</th>
            <th class="p-3">Emotion</th>
            <th class="p-3">Note</th>
            <th class="p-3">Action</th>
          </tr>
        </thead>

        <tbody>
          <tr v-for="(j, i) in journals" :key="i">
            <td class="p-3 text-center">{{ j.date }}</td>
            <td class="p-3 text-center">{{ j.symbol }}</td>
            <td class="p-3 text-center">{{ j.side }}</td>
            <td class="p-3 text-center">{{ j.entry }}</td>
            <td class="p-3 text-center">{{ j.exit }}</td>

            <td
              class="p-3 text-center font-bold"
              :class="j.pnl >= 0 ? 'text-green-400' : 'text-red-400'"
            >
              {{ j.pnl.toFixed(2) }}
            </td>

            <td class="p-3 text-center">{{ j.emotion }}</td>
            <td class="p-3">{{ j.note }}</td>

            <td class="p-3 text-center">
              <button
                @click="deleteJournal(i)"
                class="bg-red-600 px-3 py-1 rounded"
              >
                Delete
              </button>
            </td>
          </tr>

          <tr v-if="journals.length === 0">
            <td colspan="9" class="p-6 text-center text-gray-400">
              No Journal Yet
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script>
export default {
  components: {
    Card: {
      props: ["title", "value"],
      template: `
      <div class="bg-white/5 p-6 rounded-2xl border border-white/10">
        <p class="text-gray-400">{{ title }}</p>
        <h3 class="text-2xl font-bold mt-2">
          {{ Number(value).toFixed(2) }}
        </h3>
      </div>
      `,
    },
  },
};
</script>

<style>
.input {
  @apply bg-black/30 p-2 rounded-lg border border-white/10;
}
</style>
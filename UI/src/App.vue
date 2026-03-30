<script setup>
import { computed, onMounted, onUnmounted, reactive, ref } from "vue";

const apiBasePath = import.meta.env.VITE_API_BASE_PATH || "/api";
const viewerRefreshMs = Number(import.meta.env.VITE_NOTIFY_REFRESH_MS || 8000);
const viewerMode = ref(isViewerMode());

const createForm = reactive({
  customerId: "customer-123",
  sku: "sku-1",
  name: "Keyboard",
  quantity: 1,
  unitPrice: 350
});

const getForm = reactive({
  orderId: ""
});

const statusForm = reactive({
  orderId: "",
  status: "processing"
});

const listForm = reactive({
  status: "created"
});

const busy = reactive({
  create: false,
  get: false,
  update: false,
  list: false
});

const feedback = reactive({
  create: "",
  get: "",
  update: "",
  list: ""
});

const feedbackType = reactive({
  create: "ok",
  get: "ok",
  update: "ok",
  list: "ok"
});

const lastOrder = ref(null);
const listedOrders = ref([]);
const viewerOrders = ref([]);

const viewerState = reactive({
  loading: false,
  error: "",
  lastRefresh: ""
});

let viewerTimer = null;

const statusOptions = ["created", "processing", "shipped", "delivered"];

const lastStatus = computed(() => {
  if (!lastOrder.value) {
    return "n/a";
  }

  return lastOrder.value.status || "unknown";
});

const viewerCounts = computed(() => {
  const counts = {
    created: 0,
    processing: 0,
    shipped: 0,
    delivered: 0
  };

  for (const entity of viewerOrders.value) {
    if (counts[entity.status] !== undefined) {
      counts[entity.status] += 1;
    }
  }

  return counts;
});

const viewerClock = computed(() => {
  if (!viewerState.lastRefresh) {
    return "waiting first refresh";
  }
  return new Date(viewerState.lastRefresh).toLocaleTimeString();
});

function isViewerMode() {
  if (typeof window === "undefined") {
    return false;
  }

  if (window.location.pathname === "/viewer") {
    return true;
  }

  const params = new URLSearchParams(window.location.search);
  return params.get("mode") === "viewer";
}

function setNotice(area, message, type = "ok") {
  feedback[area] = message;
  feedbackType[area] = type;
}

async function request(path, init) {
  const response = await fetch(`${apiBasePath}${path}`, {
    headers: {
      "Content-Type": "application/json"
    },
    ...init
  });

  const bodyText = await response.text();
  let body = null;

  if (bodyText) {
    try {
      body = JSON.parse(bodyText);
    } catch {
      body = { message: bodyText };
    }
  }

  if (!response.ok) {
    const message = body?.message || `Request failed with status ${response.status}`;
    throw new Error(message);
  }

  return body;
}

async function createOrder() {
  busy.create = true;
  setNotice("create", "", "ok");

  try {
    const payload = {
      customer_id: createForm.customerId,
      items: [
        {
          sku: createForm.sku,
          name: createForm.name,
          quantity: Number(createForm.quantity),
          unit_price: Number(createForm.unitPrice)
        }
      ]
    };

    const result = await request("/orders", {
      method: "POST",
      body: JSON.stringify(payload)
    });

    lastOrder.value = result;
    getForm.orderId = result.id || "";
    statusForm.orderId = result.id || "";
    setNotice("create", "Order created successfully.", "ok");
  } catch (error) {
    setNotice("create", error.message, "error");
  } finally {
    busy.create = false;
  }
}

async function getOrder() {
  busy.get = true;
  setNotice("get", "", "ok");

  try {
    const id = getForm.orderId.trim();

    if (!id) {
      throw new Error("Please provide an order id.");
    }

    const result = await request(`/orders/${id}`, {
      method: "GET"
    });

    lastOrder.value = result;
    statusForm.orderId = result.id || id;
    setNotice("get", "Order loaded.", "ok");
  } catch (error) {
    setNotice("get", error.message, "error");
  } finally {
    busy.get = false;
  }
}

async function updateStatus() {
  busy.update = true;
  setNotice("update", "", "ok");

  try {
    const id = statusForm.orderId.trim();

    if (!id) {
      throw new Error("Please provide an order id.");
    }

    const result = await request(`/orders/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status: statusForm.status })
    });

    lastOrder.value = result;
    setNotice("update", "Status updated.", "ok");
  } catch (error) {
    setNotice("update", error.message, "error");
  } finally {
    busy.update = false;
  }
}

async function listOrdersByStatus() {
  busy.list = true;
  setNotice("list", "", "ok");

  try {
    const targetStatus = listForm.status;
    const result = await request(`/orders?status=${encodeURIComponent(targetStatus)}`, {
      method: "GET"
    });

    listedOrders.value = Array.isArray(result) ? result : [];
    setNotice("list", `Loaded ${listedOrders.value.length} order(s).`, "ok");
  } catch (error) {
    listedOrders.value = [];
    setNotice("list", error.message, "error");
  } finally {
    busy.list = false;
  }
}

function clearListedOrders() {
  listedOrders.value = [];
  setNotice("list", "List cleared.", "ok");
}

function sortByLatestUpdateDesc(rows) {
  return rows.sort((a, b) => {
    const aTime = Date.parse(a.updated_at || a.created_at || 0);
    const bTime = Date.parse(b.updated_at || b.created_at || 0);
    return bTime - aTime;
  });
}

async function refreshViewer() {
  viewerState.loading = true;
  viewerState.error = "";

  try {
    const grouped = await Promise.all(
      statusOptions.map((status) => request(`/orders?status=${encodeURIComponent(status)}`, { method: "GET" }))
    );

    const flattened = grouped.flatMap((entries) => (Array.isArray(entries) ? entries : []));
    viewerOrders.value = sortByLatestUpdateDesc(flattened).slice(0, 50);
    viewerState.lastRefresh = new Date().toISOString();
  } catch (error) {
    viewerState.error = error.message;
  } finally {
    viewerState.loading = false;
  }
}

onMounted(() => {
  if (!viewerMode.value) {
    return;
  }

  refreshViewer();
  viewerTimer = setInterval(refreshViewer, viewerRefreshMs);
});

onUnmounted(() => {
  if (viewerTimer) {
    clearInterval(viewerTimer);
  }
});
</script>

<template>
  <main v-if="viewerMode" class="viewer-page">
    <header class="viewer-header">
      <h1>Orders Notify Viewer</h1>
      <p>Passive monitoring screen. Refresh interval: {{ Math.floor(viewerRefreshMs / 1000) }}s</p>
      <p>Last refresh: {{ viewerClock }}</p>
    </header>

    <section class="viewer-metrics">
      <article class="metric-card">
        <h2>Created</h2>
        <p>{{ viewerCounts.created }}</p>
      </article>
      <article class="metric-card">
        <h2>Processing</h2>
        <p>{{ viewerCounts.processing }}</p>
      </article>
      <article class="metric-card">
        <h2>Shipped</h2>
        <p>{{ viewerCounts.shipped }}</p>
      </article>
      <article class="metric-card">
        <h2>Delivered</h2>
        <p>{{ viewerCounts.delivered }}</p>
      </article>
    </section>

    <p v-if="viewerState.loading" class="viewer-meta">Refreshing feed...</p>
    <p v-if="viewerState.error" class="viewer-meta viewer-error">{{ viewerState.error }}</p>

    <section class="viewer-feed">
      <article v-for="entry in viewerOrders" :key="entry.id" class="viewer-row">
        <div>
          <h3>{{ entry.customer_id }}</h3>
          <p>{{ entry.id }}</p>
        </div>
        <div class="viewer-status" :data-status="entry.status">{{ entry.status }}</div>
        <div>
          <p>Total: {{ entry.total_amount }}</p>
          <p>Updated: {{ entry.updated_at }}</p>
        </div>
      </article>
    </section>
  </main>

  <main v-else class="page">
    <section class="hero">
      <h1>Orders Console</h1>
      <p>Simple UI for create, lookup, and status updates over the Orders API.</p>
      <div class="status-badge">Current status: {{ lastStatus }}</div>
      <a class="viewer-link" href="/viewer" target="_blank" rel="noreferrer">Open notify viewer</a>
    </section>

    <section class="grid">
      <article class="panel create">
        <h2>Create order</h2>
        <form @submit.prevent="createOrder">
          <div class="row">
            <div class="field half">
              <label for="customerId">Customer ID</label>
              <input id="customerId" v-model="createForm.customerId" required />
            </div>
            <div class="field half">
              <label for="sku">SKU</label>
              <input id="sku" v-model="createForm.sku" required />
            </div>
          </div>

          <div class="field">
            <label for="name">Item name</label>
            <input id="name" v-model="createForm.name" required />
          </div>

          <div class="row">
            <div class="field half">
              <label for="quantity">Quantity</label>
              <input id="quantity" v-model.number="createForm.quantity" type="number" min="1" required />
            </div>
            <div class="field half">
              <label for="unitPrice">Unit price</label>
              <input id="unitPrice" v-model.number="createForm.unitPrice" type="number" min="0" step="0.01" required />
            </div>
          </div>

          <button :disabled="busy.create" type="submit">{{ busy.create ? "Creating..." : "Create order" }}</button>
          <p class="helper">Creates one-item orders to keep recruiter demos quick.</p>
        </form>
        <p v-if="feedback.create" :class="`notice ${feedbackType.create}`">{{ feedback.create }}</p>
      </article>

      <article class="panel get">
        <h2>Get by ID</h2>
        <form @submit.prevent="getOrder">
          <div class="field">
            <label for="getOrderId">Order ID</label>
            <input id="getOrderId" v-model="getForm.orderId" placeholder="24-char Mongo id" required />
          </div>
          <button :disabled="busy.get" type="submit">{{ busy.get ? "Loading..." : "Load order" }}</button>
        </form>
        <p v-if="feedback.get" :class="`notice ${feedbackType.get}`">{{ feedback.get }}</p>
      </article>

      <article class="panel update">
        <h2>Update status</h2>
        <form @submit.prevent="updateStatus">
          <div class="field">
            <label for="statusOrderId">Order ID</label>
            <input id="statusOrderId" v-model="statusForm.orderId" placeholder="24-char Mongo id" required />
          </div>
          <div class="field">
            <label for="status">Target status</label>
            <select id="status" v-model="statusForm.status">
              <option v-for="statusOption in statusOptions" :key="statusOption" :value="statusOption">
                {{ statusOption }}
              </option>
            </select>
          </div>
          <button :disabled="busy.update" type="submit">{{ busy.update ? "Updating..." : "Update status" }}</button>
        </form>
        <p v-if="feedback.update" :class="`notice ${feedbackType.update}`">{{ feedback.update }}</p>
      </article>

      <article class="panel list">
        <h2>List by status</h2>
        <form @submit.prevent="listOrdersByStatus">
          <div class="field">
            <label for="listStatus">Status</label>
            <select id="listStatus" v-model="listForm.status">
              <option v-for="statusOption in statusOptions" :key="statusOption" :value="statusOption">
                {{ statusOption }}
              </option>
            </select>
          </div>
          <div class="button-row">
            <button :disabled="busy.list" type="submit">{{ busy.list ? "Listing..." : "List orders" }}</button>
            <button :disabled="busy.list && listedOrders.length === 0" class="secondary" type="button" @click="clearListedOrders">
              Clear
            </button>
          </div>
        </form>
        <p v-if="feedback.list" :class="`notice ${feedbackType.list}`">{{ feedback.list }}</p>
        <div v-if="listedOrders.length > 0" class="result">{{ JSON.stringify(listedOrders, null, 2) }}</div>
      </article>

      <article class="panel" v-if="lastOrder">
        <h2>Last order payload</h2>
        <div class="result">{{ JSON.stringify(lastOrder, null, 2) }}</div>
      </article>
    </section>
  </main>
</template>

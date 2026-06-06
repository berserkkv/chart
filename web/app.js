(() => {
  const COLORS = {
    bg: '#0b0e11',
    grid: '#1e2733',
    text: '#787b86',
    ema: '#42a5f5',
    bottom: '#26a69a',
    top: '#ef5350',
    oversold: 'rgba(255, 152, 0, 0.18)',
    overbought: 'rgba(76, 175, 80, 0.18)',
  };

  const state = {
    symbol: 'BTCUSDT',
    interval: '4h',
    loading: false,
  };

  const chartEl = document.getElementById('chart');
  const statusEl = document.getElementById('status');
  const symbolSelect = document.getElementById('symbol-select');
  const intervalGroup = document.getElementById('interval-group');
  const syncBtn = document.getElementById('sync-btn');

  const chart = LightweightCharts.createChart(chartEl, {
    layout: {
      background: { color: COLORS.bg },
      textColor: COLORS.text,
    },
    grid: {
      vertLines: { color: COLORS.grid },
      horzLines: { color: COLORS.grid },
    },
    rightPriceScale: { borderColor: COLORS.grid },
    timeScale: {
      borderColor: COLORS.grid,
      timeVisible: true,
      secondsVisible: false,
    },
    crosshair: { mode: LightweightCharts.CrosshairMode.Normal },
  });

  const candleSeries = chart.addCandlestickSeries({
    upColor: '#089981',
    downColor: '#f23645',
    borderUpColor: '#089981',
    borderDownColor: '#f23645',
    wickUpColor: '#089981',
    wickDownColor: '#f23645',
  });

  const emaSeries = chart.addLineSeries({
    color: COLORS.ema,
    lineWidth: 2,
    priceLineVisible: false,
    lastValueVisible: true,
    title: 'Base EMA',
  });

  const bottomSeries = chart.addLineSeries({
    color: COLORS.bottom,
    lineWidth: 1,
    priceLineVisible: false,
    lastValueVisible: false,
    title: 'Bottom',
  });

  const topSeries = chart.addLineSeries({
    color: COLORS.top,
    lineWidth: 1,
    priceLineVisible: false,
    lastValueVisible: false,
    title: 'Top',
  });

  class ZoneHighlightPrimitive {
    constructor() {
      this._zones = [];
      this._chart = null;
      this._series = null;
      this._requestUpdate = null;
    }

    attached({ chart, series, requestUpdate }) {
      this._chart = chart;
      this._series = series;
      this._requestUpdate = requestUpdate;
    }

    detached() {
      this._chart = null;
      this._series = null;
      this._requestUpdate = null;
    }

    setZones(zones) {
      this._zones = zones;
      if (this._requestUpdate) this._requestUpdate();
    }

    updateAllViews() {}

    paneViews() {
      return [new ZonePaneView(this)];
    }
  }

  class ZonePaneView {
    constructor(source) {
      this._source = source;
    }

    update() {}

    renderer() {
      return new ZoneRenderer(this._source);
    }

    zOrder() {
      return 'bottom';
    }
  }

  class ZoneRenderer {
    constructor(source) {
      this._source = source;
    }

    draw(target) {
      const source = this._source;
      const chart = source._chart;
      const series = source._series;
      if (!chart || !series || !source._zones.length) return;

      const timeScale = chart.timeScale();
      const visible = timeScale.getVisibleLogicalRange();
      if (!visible) return;

      target.useBitmapCoordinateSpace((scope) => {
        const ctx = scope.context;
        const h = scope.bitmapSize.height;

        for (const zone of source._zones) {
          const x = timeScale.timeToCoordinate(zone.time);
          if (x === null) continue;

          const barSpacing = timeScale.options().barSpacing || 6;
          const half = (barSpacing * scope.horizontalPixelRatio) / 2;
          const px = Math.round(x * scope.horizontalPixelRatio);

          ctx.fillStyle = zone.zone === 'oversold' ? COLORS.oversold : COLORS.overbought;
          ctx.fillRect(px - half, 0, half * 2, h);
        }
      });
    }
  }

  const zonePrimitive = new ZoneHighlightPrimitive();
  candleSeries.attachPrimitive(zonePrimitive);

  function msToChartTime(ms) {
    return Math.floor(ms / 1000);
  }

  function setStatus(text) {
    statusEl.textContent = text;
  }

  function setLoading(loading) {
    state.loading = loading;
    syncBtn.disabled = loading;
    symbolSelect.disabled = loading;
    intervalGroup.querySelectorAll('button').forEach((b) => {
      b.disabled = loading;
    });
  }

  async function loadChart({ forceSync = false } = {}) {
    setLoading(true);
    setStatus(`Syncing ${state.symbol} ${state.interval.toUpperCase()}…`);

    try {
      if (forceSync) {
        await fetch(`/api/sync?symbol=${state.symbol}&interval=${state.interval}`, { method: 'POST' });
      }

      const res = await fetch(`/api/chart?symbol=${state.symbol}&interval=${state.interval}`);
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(err.error || `HTTP ${res.status}`);
      }

      const data = await res.json();
      applyChartData(data);
      const last = data.candles[data.candles.length - 1];
      setStatus(
        `${data.symbol} · ${data.interval.toUpperCase()} · ${data.candles.length.toLocaleString()} bars · ` +
        `EMA(${data.config.Length}) · last ${last ? new Date(last.time).toUTCString() : '—'}`
      );
    } catch (err) {
      console.error(err);
      setStatus(`Error: ${err.message}`);
    } finally {
      setLoading(false);
    }
  }

  function applyChartData(data) {
    const candles = data.candles.map((c) => ({
      time: msToChartTime(c.time),
      open: c.open,
      high: c.high,
      low: c.low,
      close: c.close,
    }));

    const ema = [];
    const bottom = [];
    const top = [];
    const zones = [];

    for (const b of data.bands) {
      if (!b.baseEma) continue;
      const t = msToChartTime(b.time);
      ema.push({ time: t, value: b.baseEma });
      bottom.push({ time: t, value: b.bottomLine });
      top.push({ time: t, value: b.topLine });
      if (b.zone === 'oversold' || b.zone === 'overbought') {
        zones.push({ time: t, zone: b.zone });
      }
    }

    candleSeries.setData(candles);
    emaSeries.setData(ema);
    bottomSeries.setData(bottom);
    topSeries.setData(top);
    zonePrimitive.setZones(zones);

    chart.timeScale().fitContent();
  }

  symbolSelect.addEventListener('change', () => {
    state.symbol = symbolSelect.value;
    loadChart();
  });

  intervalGroup.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-interval]');
    if (!btn || state.loading) return;

    state.interval = btn.dataset.interval;
    intervalGroup.querySelectorAll('button').forEach((b) => b.classList.remove('active'));
    btn.classList.add('active');
    loadChart();
  });

  syncBtn.addEventListener('click', () => loadChart({ forceSync: true }));

  window.addEventListener('resize', () => {
    chart.applyOptions({
      width: chartEl.clientWidth,
      height: chartEl.clientHeight,
    });
  });

  chart.applyOptions({
    width: chartEl.clientWidth,
    height: chartEl.clientHeight,
  });

  loadChart();
})();

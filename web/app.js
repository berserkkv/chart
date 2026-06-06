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
    long: '#26a69a',
    short: '#ef5350',
    equity: '#2962ff',
  };

  const state = {
    symbol: 'BTCUSDT',
    interval: '4h',
    loading: false,
    backtesting: false,
    lastBacktest: null,
  };

  const chartEl = document.getElementById('chart');
  const equityEl = document.getElementById('equity-chart');
  const statusEl = document.getElementById('status');
  const symbolSelect = document.getElementById('symbol-select');
  const intervalGroup = document.getElementById('interval-group');
  const syncBtn = document.getElementById('sync-btn');
  const backtestBtn = document.getElementById('backtest-btn');
  const backtestStatusEl = document.getElementById('backtest-status');
  const statsGridEl = document.getElementById('stats-grid');
  const rewardInput = document.getElementById('reward-input');
  const riskInput = document.getElementById('risk-input');
  const capitalInput = document.getElementById('capital-input');

  const chart = LightweightCharts.createChart(chartEl, {
    layout: { background: { color: COLORS.bg }, textColor: COLORS.text },
    grid: { vertLines: { color: COLORS.grid }, horzLines: { color: COLORS.grid } },
    rightPriceScale: { borderColor: COLORS.grid },
    timeScale: { borderColor: COLORS.grid, timeVisible: true, secondsVisible: false },
    crosshair: { mode: LightweightCharts.CrosshairMode.Normal },
  });

  const equityChart = LightweightCharts.createChart(equityEl, {
    layout: { background: { color: COLORS.bg }, textColor: COLORS.text },
    grid: { vertLines: { visible: false }, horzLines: { color: COLORS.grid } },
    rightPriceScale: { borderColor: COLORS.grid },
    timeScale: { borderColor: COLORS.grid, visible: false },
    crosshair: { mode: LightweightCharts.CrosshairMode.Magnet },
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

  const equitySeries = equityChart.addAreaSeries({
    lineColor: COLORS.equity,
    topColor: 'rgba(41, 98, 255, 0.35)',
    bottomColor: 'rgba(41, 98, 255, 0.02)',
    lineWidth: 2,
    priceLineVisible: false,
    lastValueVisible: true,
  });

  class ZoneHighlightPrimitive {
    constructor() {
      this._zones = [];
      this._chart = null;
      this._requestUpdate = null;
    }

    attached({ chart, requestUpdate }) {
      this._chart = chart;
      this._requestUpdate = requestUpdate;
    }

    detached() {
      this._chart = null;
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
      if (!chart || !source._zones.length) return;

      const timeScale = chart.timeScale();
      if (!timeScale.getVisibleLogicalRange()) return;

      target.useBitmapCoordinateSpace((scope) => {
        const ctx = scope.context;
        const h = scope.bitmapSize.height;
        const barSpacing = timeScale.options().barSpacing || 6;
        const half = (barSpacing * scope.horizontalPixelRatio) / 2;

        for (const zone of source._zones) {
          const x = timeScale.timeToCoordinate(zone.time);
          if (x === null) continue;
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

  function fmtPct(v) {
    if (v == null || Number.isNaN(v)) return '—';
    const sign = v >= 0 ? '+' : '';
    return `${sign}${v.toFixed(2)}%`;
  }

  function fmtR(v) {
    if (v == null || Number.isNaN(v)) return '—';
    const sign = v >= 0 ? '+' : '';
    return `${sign}${v.toFixed(2)}R`;
  }

  function setStatus(text) {
    statusEl.textContent = text;
  }

  function setBacktestStatus(kind, message) {
    backtestStatusEl.className = `backtest-status ${kind}`;
    backtestStatusEl.textContent = message;
    statsGridEl.classList.toggle('pending', kind === 'running');
  }

  function updateControls() {
    const blocked = state.loading || state.backtesting;
    syncBtn.disabled = blocked;
    symbolSelect.disabled = blocked;
    intervalGroup.querySelectorAll('button').forEach((b) => {
      b.disabled = blocked;
    });
    backtestBtn.disabled = blocked;
    backtestBtn.textContent = state.backtesting ? 'Running…' : 'Run Backtest';
  }

  function setBusy(loading) {
    state.loading = loading;
    updateControls();
  }

  function setBacktesting(running) {
    state.backtesting = running;
    updateControls();
  }

  async function loadChart({ forceSync = false, runBacktestAfter = true } = {}) {
    setBusy(true);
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

      if (runBacktestAfter) {
        await runBacktest();
      } else if (state.lastBacktest) {
        applyTradeMarkers(state.lastBacktest.trades);
      }
    } catch (err) {
      console.error(err);
      setStatus(`Error: ${err.message}`);
    } finally {
      setBusy(false);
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

  function applyTradeMarkers(trades) {
    if (!trades.length) {
      candleSeries.setMarkers([]);
      return;
    }

    const markers = [];
    for (const t of trades) {
      const entryT = msToChartTime(t.entryTime);
      const exitT = t.exitTime ? msToChartTime(t.exitTime) : null;
      const sameBar = exitT != null && exitT === entryT;

      if (t.side === 'long') {
        markers.push({
          time: entryT,
          position: 'belowBar',
          color: COLORS.long,
          shape: 'arrowUp',
          text: sameBar ? 'L×' : 'L',
        });
      } else {
        markers.push({
          time: entryT,
          position: 'aboveBar',
          color: COLORS.short,
          shape: 'arrowDown',
          text: sameBar ? 'S×' : 'S',
        });
      }

      if (exitT != null && t.exitReason && t.exitReason !== 'open' && !sameBar) {
        const win = (t.pnlR ?? 0) >= 0;
        markers.push({
          time: exitT,
          position: t.side === 'long' ? 'aboveBar' : 'belowBar',
          color: win ? COLORS.long : COLORS.short,
          shape: 'circle',
          text: t.exitReason === 'tp' ? 'TP' : 'SL',
        });
      }
    }

    markers.sort((a, b) => a.time - b.time || a.text.localeCompare(b.text));
    candleSeries.setMarkers(markers);
  }

  function renderStats(result) {
    const s = result.stats;
    document.getElementById('stat-trades').textContent = String(s.totalTrades);
    document.getElementById('stat-winrate').textContent =
      s.totalTrades ? `${s.winRate.toFixed(1)}%` : '—';

    const netREl = document.getElementById('stat-netr');
    netREl.textContent = fmtR(s.netR);
    netREl.className = 'stat-value ' + (s.netR >= 0 ? 'positive' : 'negative');

    const retEl = document.getElementById('stat-return');
    retEl.textContent = fmtPct(s.netReturnPct);
    retEl.className = 'stat-value ' + (s.netReturnPct >= 0 ? 'positive' : 'negative');

    document.getElementById('stat-pf').textContent =
      s.profitFactor != null && Number.isFinite(s.profitFactor) ? s.profitFactor.toFixed(2) : '∞';
    document.getElementById('stat-dd').textContent = fmtPct(-s.maxDrawdownPct);
    document.getElementById('stat-sides').textContent = `${s.longTrades} / ${s.shortTrades}`;
    document.getElementById('stat-avg').textContent =
      `${fmtR(s.avgWinR)} / ${fmtR(s.avgLossR)}`;

    document.getElementById('trades-count').textContent =
      s.totalTrades ? `(${s.totalTrades})` : '';
  }

  function renderTradesTable(trades) {
    const tbody = document.getElementById('trades-body');
    tbody.innerHTML = '';

    const recent = [...trades].reverse().slice(0, 100);
    for (const t of recent) {
      const tr = document.createElement('tr');
      const sideClass = t.side === 'long' ? 'long' : 'short';
      const resultClass = (t.pnlR ?? 0) >= 0 ? 'win' : 'loss';
      const result =
        t.exitReason === 'open' ? 'open' : t.exitReason === 'tp' ? 'TP' : 'SL';

      tr.innerHTML = `
        <td class="${sideClass}">${t.side.toUpperCase()}</td>
        <td>${new Date(t.entryTime).toISOString().slice(0, 16).replace('T', ' ')}</td>
        <td>${t.exitTime ? new Date(t.exitTime).toISOString().slice(0, 16).replace('T', ' ') : '—'}</td>
        <td class="${resultClass}">${t.pnlR != null ? fmtR(t.pnlR) : '—'}</td>
        <td class="${resultClass}">${result}</td>
      `;
      tbody.appendChild(tr);
    }
  }

  function renderEquityCurve(curve) {
    if (!curve.length) {
      equitySeries.setData([]);
      return;
    }

    const byTime = new Map();
    for (const p of curve) {
      byTime.set(msToChartTime(p.time), p.equity);
    }

    const points = [...byTime.entries()]
      .sort((a, b) => a[0] - b[0])
      .map(([time, value]) => ({ time, value }));

    equitySeries.setData(points);
    equityChart.timeScale().fitContent();
  }

  async function runBacktest() {
    const reward = parseFloat(rewardInput.value) || 5;
    const risk = parseFloat(riskInput.value) || 2;
    const capital = parseFloat(capitalInput.value) || 10000;

    setBacktesting(true);
    setBacktestStatus('running', `Running backtest on ${state.symbol} ${state.interval.toUpperCase()} (${reward}:${risk})…`);
    setStatus(`Backtesting ${state.symbol} ${state.interval.toUpperCase()}…`);

    try {
      const qs = new URLSearchParams({
        symbol: state.symbol,
        interval: state.interval,
        reward: String(reward),
        risk: String(risk),
        capital: String(capital),
      });

      const res = await fetch(`/api/backtest?${qs}`);
      const raw = await res.text();
      if (!res.ok) {
        let msg = `HTTP ${res.status}`;
        try {
          const err = JSON.parse(raw);
          msg = err.error || msg;
        } catch (_) { /* ignore */ }
        throw new Error(msg);
      }

      const result = JSON.parse(raw);
      if (!result.stats) {
        throw new Error('Invalid backtest response from server');
      }

      state.lastBacktest = result;
      renderStats(result);
      renderTradesTable(result.trades || []);

      try {
        renderEquityCurve(result.equityCurve || []);
      } catch (err) {
        console.warn('Equity curve render failed:', err);
      }

      try {
        applyTradeMarkers(result.trades || []);
      } catch (err) {
        console.warn('Trade markers render failed:', err);
      }

      const s = result.stats;
      const summary =
        `Done · ${s.totalTrades} trades · ${s.winRate.toFixed(1)}% win rate · ` +
        `${fmtR(s.netR)} · ${fmtPct(s.netReturnPct)} return`;
      setBacktestStatus('done', summary);
      setStatus(`${state.symbol} ${state.interval.toUpperCase()} · ${summary}`);
    } catch (err) {
      console.error(err);
      setBacktestStatus('error', `Backtest failed: ${err.message}`);
      setStatus(`Backtest error: ${err.message}`);
    } finally {
      setBacktesting(false);
      resizeCharts();
    }
  }

  symbolSelect.addEventListener('change', () => {
    state.symbol = symbolSelect.value;
    loadChart();
  });

  intervalGroup.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-interval]');
    if (!btn || state.loading || state.backtesting) return;

    state.interval = btn.dataset.interval;
    intervalGroup.querySelectorAll('button').forEach((b) => b.classList.remove('active'));
    btn.classList.add('active');
    loadChart();
  });

  syncBtn.addEventListener('click', () => loadChart({ forceSync: true }));
  backtestBtn.addEventListener('click', () => runBacktest());

  [rewardInput, riskInput].forEach((el) => {
    el.addEventListener('change', () => {
      if (state.lastBacktest) runBacktest();
    });
  });

  function resizeCharts() {
    chart.applyOptions({ width: chartEl.clientWidth, height: chartEl.clientHeight });
    equityChart.applyOptions({ width: equityEl.clientWidth, height: equityEl.clientHeight });
  }

  window.addEventListener('resize', resizeCharts);
  resizeCharts();
  loadChart();
})();

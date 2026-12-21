<script lang="ts">
  let { values, class: cls = '' }: { values: number[]; class?: string } = $props();

  const W = 120;
  const H = 36;

  const path = $derived.by(() => {
    if (values.length < 2) return { line: '', area: '' };
    const max = Math.max(...values, 1);
    const step = W / (values.length - 1);
    const pts = values.map((v, i) => [i * step, H - 3 - (v / max) * (H - 6)]);
    const line = pts.map(([x, y], i) => `${i ? 'L' : 'M'}${x.toFixed(1)},${y.toFixed(1)}`).join(' ');
    return { line, area: `${line} L${W},${H} L0,${H} Z` };
  });

  const id = `spark-${Math.random().toString(36).slice(2, 8)}`;
</script>

<svg viewBox="0 0 {W} {H}" preserveAspectRatio="none" class="w-full h-9 {cls}" aria-hidden="true">
  <defs>
    <linearGradient {id} x1="0" x2="0" y1="0" y2="1">
      <stop offset="0%" stop-color="currentColor" stop-opacity="0.28" />
      <stop offset="100%" stop-color="currentColor" stop-opacity="0" />
    </linearGradient>
  </defs>
  {#if path.line}
    <path d={path.area} fill="url(#{id})" />
    <path d={path.line} fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" vector-effect="non-scaling-stroke" class="spark-line" />
  {:else}
    <line x1="0" x2={W} y1={H - 3} y2={H - 3} stroke="currentColor" stroke-opacity="0.25" stroke-dasharray="3 3" vector-effect="non-scaling-stroke" />
  {/if}
</svg>

<style>
  .spark-line {
    stroke-dasharray: 400;
    stroke-dashoffset: 400;
    animation: draw 1.1s ease-out forwards;
  }
  @keyframes draw {
    to {
      stroke-dashoffset: 0;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .spark-line {
      animation: none;
      stroke-dashoffset: 0;
    }
  }
</style>

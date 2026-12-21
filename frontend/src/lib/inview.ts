export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined') return false;
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export function inview(
  node: HTMLElement,
  callback: (visible: boolean) => void
): { destroy: () => void } {
  if (typeof IntersectionObserver === 'undefined') {
    callback(true);
    return { destroy: () => {} };
  }

  const observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        callback(entry.isIntersecting);
      }
    },
    { threshold: 0.2 }
  );

  observer.observe(node);

  return {
    destroy: () => observer.disconnect()
  };
}

/**
 * One-shot scroll-reveal action with optional stagger delay (ms).
 * Respects `prefers-reduced-motion: reduce`.
 */
export function reveal(
  node: HTMLElement,
  options?: { delay?: number }
): { destroy: () => void } {
  const delay = options?.delay ?? 0;

  if (prefersReducedMotion() || typeof IntersectionObserver === 'undefined') {
    node.style.opacity = '1';
    node.style.transform = 'none';
    return { destroy: () => {} };
  }

  node.style.opacity = '0';
  node.style.transform = 'translateY(14px)';
  node.style.transition = `opacity 520ms cubic-bezier(0.22, 1, 0.36, 1) ${delay}ms, transform 520ms cubic-bezier(0.22, 1, 0.36, 1) ${delay}ms`;

  const observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          node.style.opacity = '1';
          node.style.transform = 'translateY(0)';
          observer.disconnect();
        }
      }
    },
    { threshold: 0.12 }
  );

  observer.observe(node);

  return {
    destroy: () => observer.disconnect()
  };
}

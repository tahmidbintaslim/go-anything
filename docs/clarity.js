'use strict';
// Microsoft Clarity on the website only, and only after the visitor agrees.
// Runs on the production host alone, so previews and local copies record nothing.
(() => {
  const ID = 'zut8gtig8e';
  if (location.hostname !== 'go-anything.tahmid.space' || window.self !== window.top) return;
  const KEY = 'ga-analytics';
  let loaded = false;
  const load = () => {
    if (loaded) return;
    loaded = true;
    window.clarity = window.clarity || function () { (window.clarity.q = window.clarity.q || []).push(arguments); };
    const s = document.createElement('script');
    s.async = true;
    s.src = 'https://www.clarity.ms/tag/' + ID;
    document.head.appendChild(s);
    window.clarity('consent');
  };
  const ask = () => {
    if (document.getElementById('consent-bar')) return;
    const bar = document.createElement('section');
    bar.id = 'consent-bar';
    bar.setAttribute('aria-label', 'Analytics choice');
    bar.style.cssText = 'position:fixed;left:16px;right:16px;bottom:16px;z-index:50;max-width:560px;margin-inline:auto;display:flex;gap:12px 16px;align-items:center;flex-wrap:wrap;padding:14px 16px;border:1px solid var(--line-2);border-radius:12px;background:var(--bg-2);color:var(--ink-2);font-size:0.875rem';
    const btn = 'min-height:2.75rem;padding:0 1rem;border-radius:8px;border:1px solid var(--line-2);font:inherit;cursor:pointer;';
    bar.innerHTML = '<p style="margin:0;flex:1 1 260px;color:inherit">Can we use Microsoft Clarity to see how people use this website? It records clicks and scrolls here, never the tool on your machine. <a href="privacy.html#analytics">Details</a></p>'
      + '<div style="display:flex;gap:8px"><button type="button" data-v="no" style="' + btn + 'background:var(--bg-1);color:var(--ink)">No thanks</button>'
      + '<button type="button" data-v="yes" style="' + btn + 'background:var(--ink);color:var(--bg)">Allow</button></div>';
    bar.addEventListener('click', (e) => {
      const v = e.target.closest('button')?.dataset.v;
      if (!v) return;
      try { localStorage.setItem(KEY, v); } catch {}
      bar.remove();
      if (v === 'yes') load();
      else if (loaded) { window.clarity('consent', false); location.reload(); }
    });
    document.body.appendChild(bar);
  };
  let choice = null;
  try { choice = localStorage.getItem(KEY); } catch {}
  const start = () => { if (choice === 'yes') load(); else if (choice !== 'no') ask(); };
  if (document.readyState === 'loading') addEventListener('DOMContentLoaded', start); else start();
  // The privacy page's "Change analytics choice" button reopens the question.
  addEventListener('click', (e) => {
    if (!e.target.closest('#analytics-choice')) return;
    try { localStorage.removeItem(KEY); } catch {}
    ask();
  });
})();

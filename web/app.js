// Während eines Einlesens fragt die Seite alle 2 Sekunden den Fortschritt ab
// und lädt sich neu, sobald es zu Ende ist. Ohne Skript lädt sie sich
// stattdessen alle 5 Sekunden neu (index.html).
(() => {
  if (!document.getElementById('running')) return;
  const progress = document.getElementById('progress');
  const poll = async () => {
    try {
      const response = await fetch('/api/status', { cache: 'no-store' });
      if (response.ok) {
        const status = await response.json();
        if (!status.laeuft) {
          location.replace('/');
          return;
        }
        progress.textContent = status.fortschritt;
      }
    } catch {
      progress.textContent = 'Der Server antwortet gerade nicht.';
    }
    setTimeout(poll, 2000);
  };
  setTimeout(poll, 2000);
})();

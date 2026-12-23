// Bausteine, die Ringgrafik und Listen teilen: die Knöpfe „Im Finder öffnen“
// und „Pfad kopieren“.
import { finderHref } from './ring-math.js';

export function element(tag, attributes = {}, text) {
  const node = document.createElement(tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  if (text !== undefined) node.textContent = text;
  return node;
}

// copyText legt den Text in die Zwischenablage. navigator.clipboard gibt es nur
// bei https; die App läuft im Heimnetz ohne, deshalb der zweite Weg.
async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const focused = document.activeElement;
    const field = element('textarea', { class: 'offscreen', readonly: '' });
    field.value = text;
    document.body.append(field);
    field.select();
    const copied = document.execCommand('copy');
    field.remove();
    focused?.focus({ preventScroll: true });
    return copied;
  }
}

function copyButton(path) {
  const button = element('button', { type: 'button', class: 'small', title: path }, 'Pfad kopieren');
  button.addEventListener('click', async () => {
    const copied = await copyText(path);
    // Klappt beides nicht, steht der Pfad zum Markieren da.
    button.textContent = copied ? 'Kopiert' : path;
    if (copied) setTimeout(() => { button.textContent = 'Pfad kopieren'; }, 2000);
  });
  return button;
}

// folderButtons sind „Im Finder öffnen“ und „Pfad kopieren“ zu einem Ordner,
// soweit die Einstellungen etwas dazu nennen.
export function folderButtons(folder) {
  const buttons = [];
  const href = finderHref(folder);
  if (href) buttons.push(element('a', { href, class: 'button small' }, 'Im Finder öffnen'));
  if (folder.serverpfad) buttons.push(copyButton(folder.serverpfad));
  return buttons;
}

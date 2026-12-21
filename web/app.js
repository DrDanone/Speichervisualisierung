// Die Startseite braucht noch kein Skript. Die Datei ist da, weil die
// Content-Security-Policy nur Skripte aus der eigenen Quelle erlaubt;
// spätere Karten (Grafiken) bauen hier auf.
document.documentElement.classList.add('js');

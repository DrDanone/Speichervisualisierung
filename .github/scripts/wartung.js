// Monatliche Meldung veralteter Bausteine. Aufgerufen von
// .github/workflows/wartung.yml.
//
// GitHub prüft einmal im Monat, ob Bausteine veraltet sind
// (.github/dependabot.yml), und legt für jede Aktualisierung einen Vorschlag
// als Pull Request an. Dieses Skript macht daraus eine Karte: ein Issue mit
// dem Label „wartung“, das alle offenen Vorschläge auflistet. Gibt es die
// Karte schon, wird ihre Liste aktualisiert. Nichts wird zusammengeführt.
//
// Die Entscheidung trifft die reine Funktion plan(). Sie ist getrennt von den
// Zugriffen auf GitHub, damit sie sich ohne Netz testen lässt (wartung.test.js).

const BOT_LOGIN = 'dependabot[bot]';
const LABEL = 'wartung';
const LABEL_COLOR = 'c5def5';
const LABEL_DESCRIPTION = 'Veraltete Bausteine aktualisieren';
const TITLE_PREFIX = 'Wartung: veraltete Bausteine';
const MONTHS = [
  'Januar',
  'Februar',
  'März',
  'April',
  'Mai',
  'Juni',
  'Juli',
  'August',
  'September',
  'Oktober',
  'November',
  'Dezember',
];

// Ein Vorschlag zählt nur, wenn er wirklich von GitHubs Prüfdienst stammt.
function isUpdateProposal(pullRequest) {
  const user = pullRequest && pullRequest.user;
  return Boolean(user) && user.login === BOT_LOGIN && user.type === 'Bot';
}

// Titel der Vorschläge enthalten Namen fremder Bausteine. Sie werden deshalb
// nur als reiner Text angezeigt: ohne Zeilenumbrüche und ohne die Zeichen,
// mit denen der Textblock enden würde.
function plainText(text) {
  return String(text || '')
    .replace(/[`\r\n]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
    .slice(0, 200);
}

function formatDate(date) {
  return `${date.getUTCDate()}. ${MONTHS[date.getUTCMonth()]} ${date.getUTCFullYear()}`;
}

function buildTitle(date) {
  return `${TITLE_PREFIX} (${MONTHS[date.getUTCMonth()]} ${date.getUTCFullYear()})`;
}

function buildBody(proposals, date) {
  const lines = proposals
    .slice()
    .sort((a, b) => a.number - b.number)
    .map((pr) => `- \`${plainText(pr.title)}\` – [Vorschlag #${pr.number}](${pr.html_url})`);
  return [
    '## Ziel',
    '',
    'GitHub hat geprüft, ob Bausteine des Projekts veraltet sind (Grundbild des Containers, Automatik auf GitHub, Programmbibliotheken), und schlägt diese Aktualisierungen vor:',
    '',
    ...lines,
    '',
    '## Umfang',
    '',
    'Nichts davon aktualisiert sich von selbst. Claude prüft jeden Vorschlag, fasst zusammen, was sich ändert, und nennt Testschritte. Die automatische Prüfung muss grün sein. Markus testet und führt zusammen.',
    '',
    '## Fertig, wenn',
    '',
    '- jeder Vorschlag zusammengeführt oder mit Begründung geschlossen ist.',
    '',
    `Stand: ${formatDate(date)}. Die Liste aktualisiert sich bei der nächsten monatlichen Meldung von selbst.`,
  ].join('\n');
}

// Entscheidet, was zu tun ist.
//   pullRequests: alle offenen Pull Requests des Repos
//   issues: alle offenen Issues mit dem Label „wartung“
// Rückgabe: null (nichts zu tun) oder
//   { action: 'create', title, body } oder { action: 'update', number, body }
function plan({ pullRequests, issues, now }) {
  const proposals = pullRequests.filter(isUpdateProposal);
  if (proposals.length === 0) {
    return null;
  }

  const body = buildBody(proposals, now);
  const existing = issues.find(
    (issue) => !issue.pull_request && typeof issue.title === 'string' && issue.title.startsWith(TITLE_PREFIX)
  );
  if (existing) {
    return { action: 'update', number: existing.number, body };
  }
  return { action: 'create', title: buildTitle(now), body };
}

async function ensureLabel(github, owner, repo) {
  try {
    await github.rest.issues.getLabel({ owner, repo, name: LABEL });
  } catch (error) {
    if (error.status !== 404) throw error;
    await github.rest.issues.createLabel({
      owner,
      repo,
      name: LABEL,
      color: LABEL_COLOR,
      description: LABEL_DESCRIPTION,
    });
  }
}

// github: Zugang mit den Rechten des Workflows.
// issueClient: Zugang mit PROJECT_TOKEN. Nur ein damit angelegtes Issue löst
//   die Board-Automatik aus und landet von selbst als Karte im Backlog.
async function run({ github, issueClient, context, core, now = new Date() }) {
  const { owner, repo } = context.repo;

  const pullRequests = await github.paginate(github.rest.pulls.list, {
    owner,
    repo,
    state: 'open',
    per_page: 100,
  });
  const issues = await github.paginate(github.rest.issues.listForRepo, {
    owner,
    repo,
    state: 'open',
    labels: LABEL,
    per_page: 100,
  });

  const decision = plan({ pullRequests, issues, now });
  if (!decision) {
    core.info('Keine offenen Vorschläge: Es ist nichts veraltet, es entsteht keine Karte.');
    return { action: 'none' };
  }

  if (decision.action === 'update') {
    await github.rest.issues.update({ owner, repo, issue_number: decision.number, body: decision.body });
    core.info(`Die Wartungskarte #${decision.number} ist auf dem neuesten Stand.`);
    return { action: 'update', number: decision.number };
  }

  await ensureLabel(github, owner, repo);
  if (!issueClient) {
    core.warning(
      'Das Geheimnis PROJECT_TOKEN fehlt in den Einstellungen des Repos. Die Wartungskarte entsteht trotzdem, ' +
        'landet aber nicht von selbst auf dem Board.'
    );
  }
  const client = issueClient || github;
  const { data: created } = await client.rest.issues.create({
    owner,
    repo,
    title: decision.title,
    body: decision.body,
    labels: [LABEL],
  });
  core.info(`Wartungskarte #${created.number} angelegt.`);
  return { action: 'create', number: created.number };
}

module.exports = run;
module.exports.plan = plan;
module.exports.isUpdateProposal = isUpdateProposal;
module.exports.plainText = plainText;
module.exports.buildTitle = buildTitle;

// Tests für die monatliche Meldung veralteter Bausteine. Laufen ohne Netz mit
// dem eingebauten Testprogramm von Node: node --test .github/scripts/wartung.test.js
const test = require('node:test');
const assert = require('node:assert/strict');
const run = require('./wartung.js');
const { plan, isUpdateProposal, plainText, buildTitle } = run;

const NOW = new Date(Date.UTC(2026, 11, 2, 6, 0, 0));
const BOT = { login: 'dependabot[bot]', type: 'Bot' };

function proposal(number, title) {
  return {
    number,
    title,
    html_url: `https://github.com/DrDanone/projekt-vorlage/pull/${number}`,
    user: BOT,
  };
}

test('nur Pull Requests von GitHubs Prüfdienst zählen als Vorschlag', () => {
  assert.equal(isUpdateProposal(proposal(1, 'x')), true);
  assert.equal(isUpdateProposal({ user: { login: 'DrDanone', type: 'User' } }), false);
  // Ein Mensch, der sich wie der Dienst nennt, ist kein Dienst.
  assert.equal(isUpdateProposal({ user: { login: 'dependabot[bot]', type: 'User' } }), false);
  assert.equal(isUpdateProposal({}), false);
});

test('ohne Vorschläge entsteht keine Karte', () => {
  const pullRequests = [{ number: 3, title: 'feat: etwas', user: { login: 'DrDanone', type: 'User' } }];
  assert.equal(plan({ pullRequests, issues: [], now: NOW }), null);
  assert.equal(plan({ pullRequests: [], issues: [], now: NOW }), null);
});

test('Vorschläge ergeben eine neue Karte mit Monat im Titel und Liste', () => {
  const decision = plan({
    pullRequests: [proposal(12, 'chore: bump busybox from 1.38.0 to 1.38.1'), proposal(11, 'chore: bump actions/checkout')],
    issues: [],
    now: NOW,
  });
  assert.equal(decision.action, 'create');
  assert.equal(decision.title, 'Wartung: veraltete Bausteine (Dezember 2026)');
  assert.match(decision.body, /Vorschlag #11.*\n.*Vorschlag #12/);
  assert.match(decision.body, /`chore: bump busybox from 1\.38\.0 to 1\.38\.1`/);
  assert.match(decision.body, /pull\/12\)/);
  assert.match(decision.body, /Stand: 2\. Dezember 2026/);
  assert.match(decision.body, /## Ziel[\s\S]*## Umfang[\s\S]*## Fertig, wenn/);
});

test('gibt es schon eine offene Wartungskarte, wird sie aktualisiert', () => {
  const decision = plan({
    pullRequests: [proposal(12, 'chore: bump busybox')],
    issues: [
      { number: 20, title: 'Anderes Issue mit dem Label' },
      { number: 21, title: 'Wartung: veraltete Bausteine (November 2026)' },
    ],
    now: NOW,
  });
  assert.equal(decision.action, 'update');
  assert.equal(decision.number, 21);
  assert.match(decision.body, /Vorschlag #12/);
});

test('ein Pull Request mit passendem Titel gilt nicht als Wartungskarte', () => {
  const decision = plan({
    pullRequests: [proposal(12, 'chore: bump busybox')],
    issues: [{ number: 21, title: 'Wartung: veraltete Bausteine (November 2026)', pull_request: {} }],
    now: NOW,
  });
  assert.equal(decision.action, 'create');
});

test('Titel fremder Bausteine erscheinen nur als reiner Text', () => {
  assert.equal(plainText('bump `x`\n@jemand [link](http://example.org)'), 'bump x @jemand [link](http://example.org)');
  assert.equal(plainText(undefined), '');
  assert.equal(plainText('a'.repeat(500)).length, 200);
  const decision = plan({ pullRequests: [proposal(5, 'bump `böse`\n- [ ] Zeile')], issues: [], now: NOW });
  assert.match(decision.body, /- `bump böse - \[ \] Zeile` – \[Vorschlag #5\]/);
});

test('der Titel nennt Monat und Jahr', () => {
  assert.equal(buildTitle(new Date(Date.UTC(2027, 0, 2))), 'Wartung: veraltete Bausteine (Januar 2027)');
});

// Nachbau der GitHub-Zugänge für den Gesamtablauf.
function fakeEnv({ pullRequests = [], issues = [], labelExists = true, withIssueClient = true }) {
  const calls = [];
  const github = {
    paginate: async (method, args) => method(args),
    rest: {
      pulls: {
        list: async (args) => {
          calls.push(['listPulls', args.state]);
          return pullRequests;
        },
      },
      issues: {
        listForRepo: async (args) => {
          calls.push(['listIssues', args.labels]);
          return issues;
        },
        getLabel: async () => {
          if (!labelExists) throw Object.assign(new Error('Not Found'), { status: 404 });
          return {};
        },
        createLabel: async (args) => calls.push(['createLabel', args.name]),
        update: async (args) => calls.push(['update', args.issue_number]),
        create: async (args) => {
          calls.push(['createWithWorkflowToken', args.title, args.labels]);
          return { data: { number: 30 } };
        },
      },
    },
  };
  const issueClient = {
    rest: {
      issues: {
        create: async (args) => {
          calls.push(['createWithProjectToken', args.title, args.labels]);
          return { data: { number: 31 } };
        },
      },
    },
  };
  const messages = [];
  const core = { info: (m) => messages.push(m), warning: (m) => messages.push(`WARN ${m}`) };
  const context = { repo: { owner: 'DrDanone', repo: 'projekt-vorlage' } };
  return {
    calls,
    messages,
    args: { github, issueClient: withIssueClient ? issueClient : undefined, context, core, now: NOW },
  };
}

test('Gesamtablauf: nichts veraltet, nichts passiert', async () => {
  const env = fakeEnv({});
  assert.deepEqual(await run(env.args), { action: 'none' });
  assert.deepEqual(env.calls, [
    ['listPulls', 'open'],
    ['listIssues', 'wartung'],
  ]);
  assert.match(env.messages[0], /nichts veraltet/);
});

test('Gesamtablauf: neue Karte entsteht mit dem Board-Schlüssel, damit sie auf dem Board landet', async () => {
  const env = fakeEnv({ pullRequests: [proposal(12, 'chore: bump busybox')] });
  assert.deepEqual(await run(env.args), { action: 'create', number: 31 });
  assert.deepEqual(env.calls.slice(2), [
    ['createWithProjectToken', 'Wartung: veraltete Bausteine (Dezember 2026)', ['wartung']],
  ]);
});

test('Gesamtablauf: fehlendes Label wird vorher angelegt', async () => {
  const env = fakeEnv({ pullRequests: [proposal(12, 'chore: bump busybox')], labelExists: false });
  await run(env.args);
  assert.deepEqual(env.calls[2], ['createLabel', 'wartung']);
  assert.equal(env.calls[3][0], 'createWithProjectToken');
});

test('Gesamtablauf: ohne PROJECT_TOKEN entsteht die Karte trotzdem, mit Hinweis', async () => {
  const env = fakeEnv({ pullRequests: [proposal(12, 'chore: bump busybox')], withIssueClient: false });
  assert.deepEqual(await run(env.args), { action: 'create', number: 30 });
  assert.equal(env.calls[2][0], 'createWithWorkflowToken');
  assert.match(env.messages[0], /WARN .*PROJECT_TOKEN fehlt/);
});

test('Gesamtablauf: vorhandene Karte wird aktualisiert, es entsteht keine zweite', async () => {
  const env = fakeEnv({
    pullRequests: [proposal(12, 'chore: bump busybox')],
    issues: [{ number: 21, title: 'Wartung: veraltete Bausteine (November 2026)' }],
  });
  assert.deepEqual(await run(env.args), { action: 'update', number: 21 });
  assert.deepEqual(env.calls.slice(2), [['update', 21]]);
});

test('Gesamtablauf: andere Fehler beim Prüfen des Labels werden gemeldet', async () => {
  const env = fakeEnv({ pullRequests: [proposal(12, 'chore: bump busybox')] });
  env.args.github.rest.issues.getLabel = async () => {
    throw Object.assign(new Error('Server error'), { status: 500 });
  };
  await assert.rejects(() => run(env.args), /Server error/);
  assert.equal(env.calls.length, 2);
});

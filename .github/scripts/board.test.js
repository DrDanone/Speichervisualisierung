// Tests für die Board-Automatik. Laufen ohne Netz mit dem eingebauten
// Testprogramm von Node: node --test .github/scripts/
const test = require('node:test');
const assert = require('node:assert/strict');
const run = require('./board.js');
const { decide, readBoardConfig, findStatusOption } = run;

const COLUMNS = ['Backlog', 'Ready', 'In Progress', 'In Review', 'Ready Pull Request', 'Done'];

test('neues Issue ohne Status-Label kommt in den Backlog und bekommt das Label', () => {
  assert.deepEqual(decide({ action: 'opened', issueState: 'open', labels: ['feature'] }), {
    column: 'Backlog',
    removeLabels: [],
    addLabel: 'status: backlog',
  });
});

test('neues Issue mit Status-Label bleibt bei diesem Label', () => {
  assert.deepEqual(decide({ action: 'opened', issueState: 'open', labels: ['bug', 'status: ready'] }), {
    column: 'ready',
    removeLabels: [],
    addLabel: null,
  });
});

test('gesetztes Status-Label bestimmt die Spalte, andere Status-Labels werden entfernt', () => {
  assert.deepEqual(
    decide({
      action: 'labeled',
      eventLabel: 'status: in progress',
      issueState: 'open',
      labels: ['feature', 'status: ready', 'status: in progress'],
    }),
    { column: 'in progress', removeLabels: ['status: ready'], addLabel: null }
  );
});

test('das gesetzte Label gewinnt auch, wenn es nicht als letztes in der Liste steht', () => {
  const plan = decide({
    action: 'labeled',
    eventLabel: 'status: in review',
    issueState: 'open',
    labels: ['status: in review', 'status: in progress'],
  });
  assert.equal(plan.column, 'in review');
  assert.deepEqual(plan.removeLabels, ['status: in progress']);
});

test('anderes Label (z. B. frage) ändert nichts', () => {
  assert.equal(
    decide({ action: 'labeled', eventLabel: 'frage', issueState: 'open', labels: ['frage', 'status: ready'] }),
    null
  );
});

test('gesetztes Label, das inzwischen wieder entfernt ist: aktueller Stand zählt', () => {
  const plan = decide({
    action: 'labeled',
    eventLabel: 'status: ready',
    issueState: 'open',
    labels: ['status: in progress'],
  });
  assert.equal(plan.column, 'in progress');
  assert.deepEqual(plan.removeLabels, []);
});

test('geschlossenes Issue wandert nach Done und verliert alle Status-Labels', () => {
  assert.deepEqual(
    decide({ action: 'closed', issueState: 'closed', labels: ['feature', 'status: ready pull request'] }),
    { column: 'Done', removeLabels: ['status: ready pull request'], addLabel: null }
  );
});

test('Label an einem schon geschlossenen Issue holt es nicht aus Done zurück', () => {
  const plan = decide({
    action: 'labeled',
    eventLabel: 'status: ready',
    issueState: 'closed',
    labels: ['status: ready'],
  });
  assert.equal(plan.column, 'Done');
  assert.deepEqual(plan.removeLabels, ['status: ready']);
});

test('wiedereröffnetes Issue ohne Status-Label kommt in den Backlog', () => {
  assert.equal(decide({ action: 'reopened', issueState: 'open', labels: [] }).column, 'Backlog');
});

test('Groß- und Kleinschreibung beim Label-Präfix spielt keine Rolle', () => {
  assert.equal(
    decide({ action: 'labeled', eventLabel: 'Status: Ready', issueState: 'open', labels: ['Status: Ready'] }).column,
    'Ready'
  );
});

test('board.json eines anderen Repos wird ignoriert', () => {
  assert.equal(readBoardConfig({ repo: 'DrDanone/projekt-vorlage', board: 7 }, 'DrDanone/neues-projekt'), null);
  assert.equal(readBoardConfig({ repo: 'DrDanone/projekt-vorlage', board: 7 }, 'drdanone/Projekt-Vorlage'), 7);
});

test('unvollständige board.json führt zu einer verständlichen Fehlermeldung', () => {
  assert.throws(() => readBoardConfig({ repo: 'DrDanone/x' }, 'DrDanone/x'), /unvollständig/);
  assert.throws(() => readBoardConfig({ repo: 'DrDanone/x', board: '7' }, 'DrDanone/x'), /unvollständig/);
});

function fakeProject(columns = COLUMNS) {
  return {
    id: 'P1',
    fields: {
      nodes: [
        {},
        { id: 'F-other', name: 'Priorität', options: [{ id: 'x', name: 'Hoch' }] },
        { id: 'F1', name: 'Status', options: columns.map((name, i) => ({ id: `O${i}`, name })) },
      ],
    },
  };
}

test('Spalten werden über ihren Namen gefunden', () => {
  assert.deepEqual(findStatusOption(fakeProject(), 'ready pull request'), {
    fieldId: 'F1',
    optionId: 'O4',
    columnName: 'Ready Pull Request',
  });
});

test('fehlende Spalte meldet, welche Spalten es gibt', () => {
  assert.throws(() => findStatusOption(fakeProject(['Todo', 'Done']), 'in review'), /keine Spalte „in review“.*Todo, Done/);
});

// Nachbau der GitHub-Zugänge für den Gesamtablauf.
function fakeEnv({ action, eventLabel, issue, project = fakeProject(), config, withProjectClient = true }) {
  const calls = [];
  const github = {
    rest: {
      issues: {
        get: async () => ({ data: issue }),
        removeLabel: async (args) => calls.push(['removeLabel', args.name]),
        addLabels: async (args) => calls.push(['addLabels', args.labels]),
      },
    },
  };
  const projectClient = {
    graphql: async (query, vars) => {
      if (query.includes('repositoryOwner')) {
        calls.push(['findBoard', vars.owner, vars.number]);
        return { repositoryOwner: project ? { projectV2: project } : null };
      }
      if (query.includes('addProjectV2ItemById')) {
        calls.push(['addItem', vars.contentId]);
        return { addProjectV2ItemById: { item: { id: 'ITEM1' } } };
      }
      if (query.includes('updateProjectV2ItemFieldValue')) {
        calls.push(['setStatus', vars.itemId, vars.optionId]);
        return {};
      }
      throw new Error('unerwartete Abfrage');
    },
  };
  const messages = [];
  const core = { info: (m) => messages.push(m), warning: (m) => messages.push(`WARN ${m}`) };
  const context = {
    repo: { owner: 'DrDanone', repo: 'projekt-vorlage' },
    payload: { action, label: eventLabel ? { name: eventLabel } : undefined, issue: { number: 1 } },
  };
  return {
    calls,
    messages,
    args: {
      github,
      projectClient: withProjectClient ? projectClient : undefined,
      context,
      core,
      config: config || { repo: 'DrDanone/projekt-vorlage', board: 7 },
    },
  };
}

test('Gesamtablauf: Label setzen verschiebt die Karte und räumt Labels auf', async () => {
  const env = fakeEnv({
    action: 'labeled',
    eventLabel: 'status: in progress',
    issue: { state: 'open', node_id: 'I_1', labels: [{ name: 'status: ready' }, { name: 'status: in progress' }] },
  });
  const result = await run(env.args);
  assert.deepEqual(result, { column: 'In Progress' });
  assert.deepEqual(env.calls, [
    ['findBoard', 'DrDanone', 7],
    ['removeLabel', 'status: ready'],
    ['addItem', 'I_1'],
    ['setStatus', 'ITEM1', 'O2'],
  ]);
});

test('Gesamtablauf: neues Projekt mit board.json der Vorlage tut nichts', async () => {
  const env = fakeEnv({
    action: 'opened',
    issue: { state: 'open', node_id: 'I_1', labels: [] },
    config: { repo: 'DrDanone/anderes-projekt', board: 7 },
  });
  assert.deepEqual(await run(env.args), { skipped: 'not-configured' });
  assert.deepEqual(env.calls, []);
  assert.match(env.messages[0], /Projekt einrichten/);
});

test('Gesamtablauf: fehlende Spalte ändert weder Labels noch Board', async () => {
  const env = fakeEnv({
    action: 'opened',
    issue: { state: 'open', node_id: 'I_1', labels: [] },
    project: fakeProject(['Todo', 'Done']),
  });
  await assert.rejects(() => run(env.args), /keine Spalte/);
  assert.deepEqual(env.calls, [['findBoard', 'DrDanone', 7]]);
});

test('Gesamtablauf: fehlendes PROJECT_TOKEN wird verständlich gemeldet', async () => {
  const env = fakeEnv({
    action: 'opened',
    issue: { state: 'open', node_id: 'I_1', labels: [] },
    withProjectClient: false,
  });
  await assert.rejects(() => run(env.args), /PROJECT_TOKEN fehlt/);
});

test('Gesamtablauf: Board nicht gefunden wird verständlich gemeldet', async () => {
  const env = fakeEnv({
    action: 'opened',
    issue: { state: 'open', node_id: 'I_1', labels: [] },
    project: null,
  });
  await assert.rejects(() => run(env.args), /Board Nummer 7 von DrDanone wurde nicht gefunden/);
});

test('Gesamtablauf: schon entferntes Label stört nicht', async () => {
  const env = fakeEnv({
    action: 'closed',
    issue: { state: 'closed', node_id: 'I_1', labels: [{ name: 'status: ready' }] },
  });
  env.args.github.rest.issues.removeLabel = async () => {
    throw Object.assign(new Error('Label does not exist'), { status: 404 });
  };
  assert.deepEqual(await run(env.args), { column: 'Done' });
});

test('Gesamtablauf: andere Fehler beim Entfernen werden gemeldet', async () => {
  const env = fakeEnv({
    action: 'closed',
    issue: { state: 'closed', node_id: 'I_1', labels: [{ name: 'status: ready' }] },
  });
  env.args.github.rest.issues.removeLabel = async () => {
    throw Object.assign(new Error('Server error'), { status: 500 });
  };
  await assert.rejects(() => run(env.args), /Server error/);
});

test('Gesamtablauf: Pull Requests werden übergangen', async () => {
  const env = fakeEnv({
    action: 'labeled',
    eventLabel: 'status: ready',
    issue: { state: 'open', node_id: 'PR_1', labels: [{ name: 'status: ready' }], pull_request: {} },
  });
  assert.deepEqual(await run(env.args), { skipped: 'pull-request' });
  assert.deepEqual(env.calls, []);
});

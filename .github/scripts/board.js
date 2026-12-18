// Board-Automatik: verschiebt die Karte eines Issues in die Spalte, die zu
// seinem Status-Label passt. Aufgerufen von .github/workflows/board.yml.
//
// Ablauf: Die Entscheidung (welche Spalte, welche Labels weg oder dazu)
// trifft die reine Funktion decide(). Sie ist getrennt von den Zugriffen auf
// GitHub, damit sie sich ohne Netz testen lässt (board.test.js).

const STATUS_PREFIX = 'status: ';
const BACKLOG_LABEL = 'status: backlog';
const STATUS_FIELD_NAME = 'Status';

function isStatusLabel(name) {
  return typeof name === 'string' && name.toLowerCase().startsWith(STATUS_PREFIX);
}

// Spaltenname aus dem Label: "status: in progress" -> "in progress".
// Der Vergleich mit den Spalten des Boards geschieht ohne Groß-/Kleinschreibung.
function columnFromLabel(name) {
  return name.slice(STATUS_PREFIX.length).trim();
}

// Entscheidet anhand des aktuellen Stands des Issues, was zu tun ist.
// Es zählt der aktuelle Stand, nicht nur das Ereignis: Laufen zwei Ereignisse
// kurz nacheinander, kommt so trotzdem das richtige Ergebnis heraus.
//
// Rückgabe: null (nichts zu tun) oder
//   { column, removeLabels: [...], addLabel: string|null }
function decide({ action, eventLabel, issueState, labels }) {
  if (action === 'labeled' && !isStatusLabel(eventLabel)) {
    return null;
  }

  const statusLabels = labels.filter(isStatusLabel);

  if (issueState === 'closed') {
    return { column: 'Done', removeLabels: statusLabels, addLabel: null };
  }

  if (statusLabels.length === 0) {
    return { column: 'Backlog', removeLabels: [], addLabel: BACKLOG_LABEL };
  }

  // Das gerade gesetzte Label gewinnt. Sonst (etwa beim Wiedereröffnen) das
  // zuletzt in der Liste stehende, damit immer genau eines übrig bleibt.
  const keep =
    action === 'labeled' && statusLabels.includes(eventLabel)
      ? eventLabel
      : statusLabels[statusLabels.length - 1];

  return {
    column: columnFromLabel(keep),
    removeLabels: statusLabels.filter((name) => name !== keep),
    addLabel: null,
  };
}

// Prüft die Datei .github/board.json und liefert die Board-Nummer.
// Gehört die Datei zu einem anderen Repo (frisch aus der Vorlage angelegt,
// "Projekt einrichten" noch nicht gelaufen), wird nichts getan. So landen
// Karten eines neuen Projekts nie auf dem Board der Vorlage.
function readBoardConfig(config, repoFullName) {
  if (!config || typeof config.repo !== 'string' || !Number.isInteger(config.board)) {
    throw new Error(
      'Die Datei .github/board.json ist unvollständig. Erwartet werden "repo" und "board" (Nummer).'
    );
  }
  if (config.repo.toLowerCase() !== repoFullName.toLowerCase()) {
    return null;
  }
  return config.board;
}

const PROJECT_QUERY = `
  query ($owner: String!, $number: Int!) {
    repositoryOwner(login: $owner) {
      ... on User { projectV2(number: $number) { ...board } }
      ... on Organization { projectV2(number: $number) { ...board } }
    }
  }
  fragment board on ProjectV2 {
    id
    fields(first: 50) {
      nodes {
        ... on ProjectV2SingleSelectField { id name options { id name } }
      }
    }
  }
`;

const ADD_ITEM = `
  mutation ($projectId: ID!, $contentId: ID!) {
    addProjectV2ItemById(input: { projectId: $projectId, contentId: $contentId }) {
      item { id }
    }
  }
`;

const SET_STATUS = `
  mutation ($projectId: ID!, $itemId: ID!, $fieldId: ID!, $optionId: String!) {
    updateProjectV2ItemFieldValue(
      input: {
        projectId: $projectId
        itemId: $itemId
        fieldId: $fieldId
        value: { singleSelectOptionId: $optionId }
      }
    ) {
      projectV2Item { id }
    }
  }
`;

function findStatusOption(project, column) {
  const field = (project.fields.nodes || []).find(
    (node) => node && node.name === STATUS_FIELD_NAME && Array.isArray(node.options)
  );
  if (!field) {
    throw new Error(`Auf dem Board fehlt das Feld „${STATUS_FIELD_NAME}“ mit den Spalten.`);
  }
  const option = field.options.find((o) => o.name.toLowerCase() === column.toLowerCase());
  if (!option) {
    const known = field.options.map((o) => o.name).join(', ');
    throw new Error(
      `Auf dem Board gibt es keine Spalte „${column}“. Vorhanden sind: ${known}. ` +
        'Die Spalten müssen genau so heißen wie in CONTRIBUTING.md beschrieben.'
    );
  }
  return { fieldId: field.id, optionId: option.id, columnName: option.name };
}

// github: Zugang mit den Rechten des Workflows (Labels ändern).
//   Änderungen damit lösen die Automatik nicht erneut aus.
// projectClient: Zugang mit PROJECT_TOKEN (Board ändern).
async function run({ github, projectClient, context, core, config }) {
  const { owner, repo } = context.repo;
  const boardNumber = readBoardConfig(config, `${owner}/${repo}`);
  if (boardNumber === null) {
    core.warning(
      'Board noch nicht eingerichtet: .github/board.json gehört zu einem anderen Repo. ' +
        'Bitte „Projekt einrichten“ ausführen.'
    );
    return { skipped: 'not-configured' };
  }

  const issueNumber = context.payload.issue.number;
  // Aktuellen Stand holen statt dem Ereignis zu vertrauen (siehe decide()).
  const { data: issue } = await github.rest.issues.get({ owner, repo, issue_number: issueNumber });
  if (issue.pull_request) {
    return { skipped: 'pull-request' };
  }

  const plan = decide({
    action: context.payload.action,
    eventLabel: context.payload.label ? context.payload.label.name : undefined,
    issueState: issue.state,
    labels: issue.labels.map((l) => (typeof l === 'string' ? l : l.name)),
  });
  if (!plan) {
    return { skipped: 'no-status-label' };
  }

  if (!projectClient) {
    throw new Error(
      'Das Geheimnis PROJECT_TOKEN fehlt in den Einstellungen des Repos. Ohne es kann die Karte nicht verschoben werden.'
    );
  }

  const result = await projectClient.graphql(PROJECT_QUERY, { owner, number: boardNumber });
  const project = result.repositoryOwner && result.repositoryOwner.projectV2;
  if (!project) {
    throw new Error(`Board Nummer ${boardNumber} von ${owner} wurde nicht gefunden.`);
  }
  // Vor jeder Änderung prüfen, ob die Zielspalte existiert.
  const { fieldId, optionId, columnName } = findStatusOption(project, plan.column);

  for (const name of plan.removeLabels) {
    try {
      await github.rest.issues.removeLabel({ owner, repo, issue_number: issueNumber, name });
    } catch (error) {
      // Schon entfernt (etwa durch einen gleichzeitigen Lauf): kein Fehler.
      if (error.status !== 404) throw error;
    }
  }
  if (plan.addLabel) {
    await github.rest.issues.addLabels({ owner, repo, issue_number: issueNumber, labels: [plan.addLabel] });
  }

  // Fügt die Karte hinzu, falls sie noch nicht auf dem Board liegt; sonst
  // liefert GitHub die vorhandene Karte zurück.
  const added = await projectClient.graphql(ADD_ITEM, {
    projectId: project.id,
    contentId: issue.node_id,
  });
  const itemId = added.addProjectV2ItemById.item.id;

  await projectClient.graphql(SET_STATUS, { projectId: project.id, itemId, fieldId, optionId });

  core.info(`Issue #${issueNumber} liegt jetzt in der Spalte „${columnName}“.`);
  return { column: columnName };
}

module.exports = run;
module.exports.decide = decide;
module.exports.readBoardConfig = readBoardConfig;
module.exports.findStatusOption = findStatusOption;

// extension GoLogo : coloration (grammaire), bouton Executer qui lance le GoLogo
// installe dans une fenetre (gologo -preview), Arreter, majuscules
import * as cp from 'child_process';
import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import * as vscode from 'vscode';
import { buildArgs, candidates, findExecutable, isFile, outcome, parseVersion, procFileName, runnableProcedures } from './gologo';

const DOWNLOAD = 'https://github.com/clamy54/gologo/releases';

interface Running {
  proc: cp.ChildProcess;
  stopSent: boolean;
  tmpDir?: string;
}

let current: Running | undefined;
let request = 0; // numero de la derniere demande : une plus ancienne abandonne
let output: vscode.OutputChannel;
const checked = new Map<string, string>(); // executable -> version deja verifiee

export function activate(ctx: vscode.ExtensionContext): void {
  output = vscode.window.createOutputChannel('GoLogo');
  ctx.subscriptions.push(
    output,
    // le bouton de la barre de titre passe (uri, { groupId })
    vscode.commands.registerCommand('gologo.run', (uri?: unknown, proc?: unknown) =>
      run(uri instanceof vscode.Uri ? uri : undefined, typeof proc === 'string' ? proc : undefined)),
    vscode.commands.registerCommand('gologo.stop', stop),
    vscode.commands.registerCommand('gologo.uppercase', uppercase),
    vscode.languages.registerCodeLensProvider({ language: 'gologo' }, new Lenses()),
    vscode.workspace.onWillSaveTextDocument((e) => {
      if (e.document.languageId === 'gologo' && setting<boolean>('uppercaseOnSave', e.document.uri)) {
        e.waitUntil(Promise.resolve(upperEdits(e.document)));
      }
    }),
  );
  setRunning(false);
}

export function deactivate(): void {
  request++;
  if (current) {
    current.proc.kill();
  }
}

function setting<T>(key: string, uri?: vscode.Uri): T | undefined {
  return vscode.workspace.getConfiguration('gologo', uri).get<T>(key);
}

function setRunning(on: boolean): void {
  void vscode.commands.executeCommand('setContext', 'gologo.running', on);
}

// lance le fichier (ou une procedure sans parametre) dans une fenetre GoLogo
async function run(uri?: vscode.Uri, proc?: string): Promise<void> {
  // une relance ou un Arreter pendant les attentes (enregistrement, -version)
  // rend cette demande caduque
  const req = ++request;
  const stale = (): boolean => req !== request;
  if (!vscode.workspace.isTrusted) {
    void vscode.window.showWarningMessage(vscode.l10n.t('Running a program is disabled until this folder is trusted.'));
    return;
  }
  let doc = uri ? await vscode.workspace.openTextDocument(uri) : vscode.window.activeTextEditor?.document;
  if (!doc || doc.languageId !== 'gologo') {
    return;
  }
  if (doc.isUntitled) {
    // enregistrer sous donne un nouveau document : on reprend celui de l'editeur
    const save = vscode.l10n.t('Save');
    if (await vscode.window.showWarningMessage(vscode.l10n.t('Save the file before running it.'), save) !== save) {
      return;
    }
    await vscode.window.showTextDocument(doc);
    await vscode.commands.executeCommand('workbench.action.files.saveAs');
    doc = vscode.window.activeTextEditor?.document;
    if (!doc || doc.isUntitled || doc.languageId !== 'gologo') {
      return;
    }
  }
  // l'enregistrement peut changer le document (majuscules) : on relit apres
  if (doc.isDirty && !await doc.save()) {
    return;
  }
  const saved = doc.isUntitled ? undefined : await vscode.workspace.openTextDocument(doc.uri);
  if (!saved || saved.uri.scheme !== 'file') {
    void vscode.window.showErrorMessage(vscode.l10n.t('GoLogo can only run a file stored on this computer.'));
    return;
  }

  const exe = await executable();
  if (!exe || stale()) {
    return;
  }

  let file = saved.uri.fsPath;
  let tmpDir: string | undefined;
  if (proc) {
    // le fichier, puis l'appel de la procedure, dans un fichier a part. le nom
    // ne garde que lettres et chiffres : il ne sort pas du dossier temporaire
    try {
      tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'gologo-'));
      file = path.join(tmpDir, procFileName(proc));
      fs.writeFileSync(file, saved.getText() + '\n' + proc + '\n');
    } catch (err) {
      if (tmpDir) {
        fs.rmSync(tmpDir, { recursive: true, force: true });
      }
      void vscode.window.showErrorMessage(vscode.l10n.t('Cannot start GoLogo: {0}', String(err)));
      return;
    }
  }
  const folder = vscode.workspace.getWorkspaceFolder(saved.uri);
  const workDir = setting<string>('workDir', saved.uri) === 'workspace' && folder
    ? folder.uri.fsPath : path.dirname(saved.uri.fsPath);
  const lang = setting<string>('language', saved.uri) ?? 'auto';
  const english = lang === 'en' || (lang === 'auto' && !vscode.env.language.toLowerCase().startsWith('fr'));

  if (current) {
    current.proc.kill(); // une seule fenetre : la precedente se ferme
  }
  output.clear();
  output.appendLine('▶ ' + saved.uri.fsPath + (proc ? ' : ' + proc : ''));
  output.show(true);

  const child = cp.spawn(exe, buildArgs({ file, workDir, english }), { cwd: workDir, stdio: ['pipe', 'pipe', 'pipe'] });
  const me: Running = { proc: child, stopSent: false, tmpDir };
  current = me;
  setRunning(true);
  let errText = '';
  child.stdout?.setEncoding('utf8');
  child.stderr?.setEncoding('utf8');
  // une fenetre remplacee par une relance ne parle plus dans le panneau
  child.stdout?.on('data', (d: string) => {
    if (current === me) {
      output.append(d);
    }
  });
  child.stderr?.on('data', (d: string) => {
    errText += d;
    if (current === me) {
      output.append(d);
    }
  });
  child.stdin?.on('error', () => { /* fenetre deja fermee */ });
  child.on('error', (err) => {
    if (current === me) {
      void vscode.window.showErrorMessage(vscode.l10n.t('Cannot start GoLogo: {0}', err.message));
    }
  });
  child.on('close', (code) => {
    if (me.tmpDir) {
      fs.rmSync(me.tmpDir, { recursive: true, force: true });
    }
    if (current !== me) {
      return;
    }
    current = undefined;
    setRunning(false);
    switch (outcome(code)) {
      case 'ok':
        output.appendLine(vscode.l10n.t('— program finished'));
        break;
      case 'interrupted':
        output.appendLine(vscode.l10n.t('— program interrupted'));
        break;
      case 'error': {
        const msg = errText.trim().split(/\r?\n/)[0] ?? '';
        output.appendLine(vscode.l10n.t('— error: {0}', msg));
        void vscode.window.showErrorMessage('GoLogo : ' + msg);
        break;
      }
      default:
        output.appendLine(vscode.l10n.t('— GoLogo closed (code {0})', String(code)));
    }
  });
}

// 1er appui : STOP sur l'entree de gologo (comme Ctrl+C, la fenetre attend
// ensuite une touche). 2e appui : on ferme la fenetre
function stop(): void {
  request++; // un lancement en preparation n'aboutira pas
  if (!current) {
    return;
  }
  if (!current.stopSent && current.proc.stdin?.writable) {
    current.proc.stdin.write('STOP\n');
    current.stopSent = true;
    vscode.window.setStatusBarMessage(vscode.l10n.t('GoLogo: program stopped — press a key in its window to close it, or Stop again.'), 5000);
    return;
  }
  current.proc.kill();
}

// l'executable GoLogo, verifie (gologo -version). undefined : deja signale
async function executable(): Promise<string | undefined> {
  const exe = findExecutable(setting<string>('path') ?? '', candidates(process.platform, process.env, os.homedir()));
  const choose = vscode.l10n.t('Choose the executable');
  const download = vscode.l10n.t('Download GoLogo');
  const fail = async (msg: string): Promise<undefined> => {
    const pick = await vscode.window.showErrorMessage(msg, choose, download);
    if (pick === download) {
      void vscode.env.openExternal(vscode.Uri.parse(DOWNLOAD));
    } else if (pick === choose) {
      const sel = await vscode.window.showOpenDialog({ canSelectMany: false, openLabel: choose });
      if (sel && sel[0]) {
        await vscode.workspace.getConfiguration('gologo').update('path', sel[0].fsPath, vscode.ConfigurationTarget.Global);
      }
    }
    return undefined;
  };
  if (!exe) {
    return fail(vscode.l10n.t('GoLogo was not found on this computer.'));
  }
  if (!isFile(exe)) {
    return fail(vscode.l10n.t('The GoLogo executable set in the settings does not exist: {0}', exe));
  }
  if (!checked.has(exe)) {
    const version = await new Promise<string | undefined>((resolve) => {
      cp.execFile(exe, ['-version'], { timeout: 10000 }, (err, stdout) => resolve(err ? undefined : parseVersion(stdout)));
    });
    if (!version) {
      return fail(vscode.l10n.t('This GoLogo is too old to be run from VS Code: version 3.2 or later is needed ({0}).', exe));
    }
    checked.set(exe, version);
  }
  return exe;
}

// majuscules : la selection, ou tout le fichier
function uppercase(): void {
  const ed = vscode.window.activeTextEditor;
  if (!ed) {
    return;
  }
  const sels = ed.selections.filter((s) => !s.isEmpty);
  void ed.edit((b) => {
    if (sels.length === 0) {
      for (const e of upperEdits(ed.document)) {
        b.replace(e.range, e.newText);
      }
      return;
    }
    for (const s of sels) {
      b.replace(s, ed.document.getText(s).toUpperCase());
    }
  });
}

function upperEdits(doc: vscode.TextDocument): vscode.TextEdit[] {
  const text = doc.getText();
  const up = text.toUpperCase();
  if (up === text) {
    return [];
  }
  const all = new vscode.Range(doc.positionAt(0), doc.positionAt(text.length));
  return [vscode.TextEdit.replace(all, up)];
}

// liens ▶ Executer : en tete du fichier et sur chaque procedure sans parametre
class Lenses implements vscode.CodeLensProvider {
  provideCodeLenses(doc: vscode.TextDocument): vscode.CodeLens[] {
    if (!setting<boolean>('codeLens', doc.uri)) {
      return [];
    }
    const top = new vscode.Range(0, 0, 0, 0);
    const out = [new vscode.CodeLens(top, { title: '▶ ' + vscode.l10n.t('Run'), command: 'gologo.run', arguments: [doc.uri] })];
    for (const p of runnableProcedures(doc.getText())) {
      out.push(new vscode.CodeLens(new vscode.Range(p.line, 0, p.line, 0), {
        title: '▶ ' + vscode.l10n.t('Run {0}', p.name), command: 'gologo.run', arguments: [doc.uri, p.name],
      }));
    }
    return out;
  }
}

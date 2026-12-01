// logique sans VS Code : recherche de l'executable, arguments, procedures
// lancables. testee par src/test
import * as fs from 'fs';
import * as path from 'path';

// emplacements d'installation habituels, puis le PATH
export function candidates(platform: string, env: NodeJS.ProcessEnv, home: string): string[] {
  const out: string[] = [];
  const exe = platform === 'win32' ? 'gologo.exe' : 'gologo';
  const join = platform === 'win32' ? path.win32.join : path.posix.join;
  if (platform === 'win32') {
    for (const base of [env['ProgramFiles'], env['ProgramFiles(x86)'], env['LOCALAPPDATA'] && join(env['LOCALAPPDATA'], 'Programs')]) {
      if (base) {
        out.push(join(base, 'GoLogo', exe));
      }
    }
  } else if (platform === 'darwin') {
    out.push('/Applications/GoLogo.app/Contents/MacOS/gologo');
    out.push(join(home, 'Applications', 'GoLogo.app', 'Contents', 'MacOS', 'gologo'));
  } else {
    out.push('/usr/bin/gologo', '/usr/local/bin/gologo');
  }
  const sep = platform === 'win32' ? ';' : ':';
  for (const dir of (env['PATH'] ?? env['Path'] ?? '').split(sep)) {
    if (dir) {
      out.push(join(dir, exe));
    }
  }
  return out;
}

export function isFile(p: string): boolean {
  try {
    return fs.statSync(p).isFile();
  } catch {
    return false;
  }
}

// l'executable : le reglage s'il est donne (meme absent, pour le signaler),
// sinon le premier emplacement qui existe
export function findExecutable(setting: string, list: string[], exists: (p: string) => boolean = isFile): string | undefined {
  if (setting.trim() !== '') {
    return setting.trim();
  }
  return list.find(exists);
}

export interface RunOptions {
  file: string;
  workDir: string;
  english: boolean;
}

// gologo -w -file f -d dossier -preview [-e] : fenetre, une touche ferme a la fin
export function buildArgs(o: RunOptions): string[] {
  const args = ['-w', '-file', o.file, '-d', o.workDir, '-preview'];
  if (o.english) {
    args.push('-e');
  }
  return args;
}

export interface Runnable {
  line: number;
  name: string;
}

// procedures sans parametre (POUR NOM / TO NAME seul sur sa ligne) : on peut
// les lancer telles quelles
export function runnableProcedures(text: string): Runnable[] {
  const out: Runnable[] = [];
  const re = /^\s*(?:POUR|TO)\s+([^\s\[\](){};:"]+)\s*(?:;.*)?$/i;
  text.split(/\r?\n/).forEach((l, line) => {
    const m = re.exec(l);
    if (m) {
      out.push({ line, name: m[1].toUpperCase() });
    }
  });
  return out;
}

// nom du fichier temporaire qui lance une procedure : lettres, chiffres et _
// seulement, pour rester dans le dossier temporaire ("..\X" ou "A/B" ne sortent pas)
export function procFileName(proc: string): string {
  return (proc.replace(/[^A-Za-z0-9_]/g, '_') || 'PROGRAMME') + '.glg';
}

// code de sortie de gologo -preview
export type Outcome = 'ok' | 'error' | 'interrupted' | 'usage' | 'other';

export function outcome(code: number | null): Outcome {
  switch (code) {
    case 0: return 'ok';
    case 1: return 'error';
    case 130: return 'interrupted';
    case 2: return 'usage';
    default: return 'other';
  }
}

// gologo -version rend une version (3.2...) ; une version plus ancienne ne
// connait pas l'option et sort en erreur
export function parseVersion(out: string): string | undefined {
  const m = /^\s*(\d+\.\d+(?:\.\d+)?)\s*$/.exec(out);
  return m ? m[1] : undefined;
}

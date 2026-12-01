import * as assert from 'node:assert/strict';
import { test } from 'node:test';
import { buildArgs, candidates, findExecutable, outcome, parseVersion, procFileName, runnableProcedures } from '../gologo';

test('emplacements Windows puis PATH', () => {
  const c = candidates('win32', { ProgramFiles: 'C:\\Program Files', LOCALAPPDATA: 'C:\\U\\AppData\\Local', PATH: 'C:\\bin;;D:\\x' }, 'C:\\U');
  assert.deepEqual(c, [
    'C:\\Program Files\\GoLogo\\gologo.exe',
    'C:\\U\\AppData\\Local\\Programs\\GoLogo\\gologo.exe',
    'C:\\bin\\gologo.exe',
    'D:\\x\\gologo.exe',
  ]);
});

test('emplacements macOS et Linux', () => {
  assert.deepEqual(candidates('darwin', { PATH: '/opt/bin' }, '/Users/a'), [
    '/Applications/GoLogo.app/Contents/MacOS/gologo',
    '/Users/a/Applications/GoLogo.app/Contents/MacOS/gologo',
    '/opt/bin/gologo',
  ]);
  assert.deepEqual(candidates('linux', {}, '/home/a'), ['/usr/bin/gologo', '/usr/local/bin/gologo']);
});

test('le reglage passe avant les emplacements', () => {
  assert.equal(findExecutable(' /x/gologo ', ['/a'], () => true), '/x/gologo');
  assert.equal(findExecutable('', ['/a', '/b'], (p) => p === '/b'), '/b');
  assert.equal(findExecutable('', ['/a'], () => false), undefined);
});

test('arguments de lancement', () => {
  assert.deepEqual(buildArgs({ file: '/p/a b.glg', workDir: '/p', english: false }),
    ['-w', '-file', '/p/a b.glg', '-d', '/p', '-preview']);
  assert.deepEqual(buildArgs({ file: 'f', workDir: 'd', english: true }).slice(-1), ['-e']);
});

test('procedures sans parametre', () => {
  const src = 'POUR CARRE :N\n  REPETE 4 [AV :N TD 90]\nFIN\npour maison ; dessin\nfin\n  TO HOUSE\nEND\nPOURSUIVRE\n';
  assert.deepEqual(runnableProcedures(src), [{ line: 3, name: 'MAISON' }, { line: 5, name: 'HOUSE' }]);
});

test('nom du fichier temporaire', () => {
  assert.equal(procFileName('CARRE'), 'CARRE.glg');
  assert.equal(procFileName('..\\\\CIBLE'), '____CIBLE.glg');
  assert.equal(procFileName('A/B'), 'A_B.glg');
  assert.equal(procFileName(''), 'PROGRAMME.glg');
});

test('codes de sortie et version', () => {
  assert.equal(outcome(0), 'ok');
  assert.equal(outcome(1), 'error');
  assert.equal(outcome(130), 'interrupted');
  assert.equal(outcome(null), 'other');
  assert.equal(parseVersion('3.2\n'), '3.2');
  assert.equal(parseVersion('flag provided but not defined: -version'), undefined);
});

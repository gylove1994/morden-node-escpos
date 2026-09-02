/**
 * Copyright (c) 2026 morden-escpos-contributors
 * SPDX-License-Identifier: MIT
 */
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { renderPrintJobToBytes, renderTemplateToBytes } from '../src/render-bytes';

const here = dirname(fileURLToPath(import.meta.url));
const jobsDir = join(here, '../../morden-escpos-go/testdata/jobs');
const goldenDir = join(here, '../../morden-escpos-go/testdata/golden');

const jobs = ['raw', 'hello', 'chinese', 'hardware'] as const;

async function main() {
  await mkdir(goldenDir, { recursive: true });

  for (const name of jobs) {
    const job = JSON.parse(await readFile(join(jobsDir, `${name}.json`), 'utf8'));
    const bytes = await renderPrintJobToBytes(job);
    await writeFile(join(goldenDir, `${name}.bin`), bytes);
    console.log(name, bytes.length);
  }

  const template = JSON.parse(await readFile(join(jobsDir, 'receipt.template.json'), 'utf8'));
  const data = JSON.parse(await readFile(join(jobsDir, 'receipt.data.json'), 'utf8'));
  const receipt = await renderTemplateToBytes(template, data);
  await writeFile(join(goldenDir, 'receipt.bin'), receipt);
  console.log('receipt', receipt.length);
}

void main();

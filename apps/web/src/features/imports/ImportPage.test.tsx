import type { Schemas } from '@kakeibo/api-client';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import {
  bank1,
  bank2,
  eur,
  food,
  renderWithRouter,
  salary,
} from '@/test/utils';
import { ImportPage } from './ImportPage';

type Preview = Schemas['ImportPreview'];
type PreviewRow = Schemas['ImportPreviewRow'];
type PreviewRequest = Schemas['ImportPreviewRequest'];

const oldBank = {
  ...bank1,
  id: '33333333-3333-4333-8333-333333333333',
  name: 'Old bank',
  archivedAt: '2026-12-02T00:00:00Z',
};
const transport = {
  ...food,
  id: 'cccccccc-cccc-4ccc-8ccc-cccccccccccc',
  name: 'Transport',
};
const oldCategory = {
  ...food,
  id: 'dddddddd-dddd-4ddd-8ddd-dddddddddddd',
  name: 'Old hobby',
  archivedAt: '2026-12-02T00:00:00Z',
};

const mapping: Schemas['CsvMapping'] = {
  delimiter: ';',
  headerLine: 1,
  headerCells: ['Data', 'Descritivo', 'Valor', 'Saldo'],
  dateColumn: 0,
  dateFormat: 'dmy',
  descriptionColumn: 1,
  amountColumn: 2,
  decimalSeparator: ',',
};

const row = (
  line: number,
  description: string,
  cents: number,
  extra: Partial<PreviewRow> = {},
): PreviewRow => ({
  line,
  status: 'new',
  key: `key-${line}`,
  date: '2026-12-20',
  amount: eur(cents),
  description,
  categoryId: cents < 0 ? food.id : salary.id,
  ...(cents > 0 ? { incomeKind: 'regular' as const, addsToBudget: false } : {}),
  ...extra,
});

const groceriesRow = row(2, 'CONTINENTE LISBOA', -3420);
const duplicateRow = row(3, 'COMPRA CARDMARKET', -1200, {
  status: 'possibleDuplicate',
  duplicateOf: { id: 't1', date: '2026-12-22', note: 'Singles' },
});
const savingsRow = row(4, 'TRF P/ POUPANCA', -20000);
const salaryRow = row(5, 'ORDENADO', 150000);
const importedRow = row(6, 'CAFE', -100, { status: 'imported' });
const errorRow: PreviewRow = {
  line: 7,
  status: 'error',
  error: 'invalid date',
};
const allRows = [
  groceriesRow,
  duplicateRow,
  savingsRow,
  salaryRow,
  importedRow,
  errorRow,
];

const previewOf = (
  rows: PreviewRow[],
  used: Schemas['CsvMapping'] = mapping,
): Preview => ({
  columns: ['Data', 'Descritivo', 'Valor', 'Saldo'],
  sample: [['20-12-2026', 'CONTINENTE LISBOA', '-34,20', '100,00']],
  mapping: used,
  rows,
});

const problem = (
  status: number,
  detail: string,
  errors?: { field: string; message: string }[],
) =>
  HttpResponse.json(
    { type: 'about:blank', title: 'Error', status, detail, errors },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );

const past: Schemas['Import'] = {
  id: 'past-1',
  sourceId: oldBank.id,
  fileName: 'november.csv',
  transactionCount: 12,
  createdAt: '2026-12-01T10:00:00Z',
};

function serve({
  rows = allRows,
  sources = [bank1, bank2, oldBank],
  imports: initial = [] as Schemas['Import'][],
  preview = (body: PreviewRequest): Response | Promise<Response> =>
    HttpResponse.json(previewOf(rows, body.mapping)),
  commit = (body: Schemas['ImportCreate']): Response | Promise<Response> =>
    HttpResponse.json(
      { importId: 'new-1', imported: body.rows.length, skipped: 0 },
      { status: 201 },
    ),
} = {}) {
  let imports = initial;
  let balance = bank1.balance;
  const previews: PreviewRequest[] = [];
  const commits: Schemas['ImportCreate'][] = [];
  const undone: string[] = [];
  const active = (request: Request) =>
    new URL(request.url).searchParams.get('includeArchived') !== 'true';
  server.use(
    http.get(`${API}/sources`, ({ request }) =>
      HttpResponse.json({
        items: sources
          .filter((s) => !active(request) || !s.archivedAt)
          .map((s) => (s.id === bank1.id ? { ...s, balance } : s)),
      }),
    ),
    http.get(`${API}/categories`, ({ request }) =>
      HttpResponse.json({
        items: [food, transport, oldCategory, salary].filter(
          (c) => !active(request) || !c.archivedAt,
        ),
      }),
    ),
    http.get(`${API}/imports`, () => HttpResponse.json({ items: imports })),
    http.post(`${API}/imports/preview`, async ({ request }) => {
      const body = (await request.json()) as PreviewRequest;
      previews.push(body);
      return preview(body);
    }),
    http.post(`${API}/imports`, async ({ request }) => {
      const body = (await request.json()) as Schemas['ImportCreate'];
      commits.push(body);
      const response = await commit(body);
      if (response.ok) balance = eur(77700);
      return response;
    }),
    http.delete(`${API}/imports/:id`, ({ params }) => {
      undone.push(String(params.id));
      imports = imports.filter((i) => i.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return { previews, commits, undone };
}

const renderPage = () =>
  renderWithRouter(
    <>
      <ImportPage />
      <Toaster />
    </>,
    '/import',
  );

async function chooseFile(source = 'Bank 1', name = 'bank.csv') {
  await screen.findByRole('option', { name: source });
  await userEvent.selectOptions(screen.getByLabelText('Source'), source);
  await upload(name);
}

const upload = (name: string, content = 'Data;Descritivo;Valor\n') =>
  userEvent.upload(
    screen.getByLabelText('Choose CSV file'),
    new File([content], name, { type: 'text/csv' }),
  );

async function openReview() {
  renderPage();
  await chooseFile();
  await screen.findByRole('heading', { name: '3. Review' });
  await screen.findAllByRole('option', { name: 'Food' });
}

const importButton = () =>
  screen.getByRole('button', { name: /^Import \d+ transactions?$/ });
const tick = (name: string) =>
  screen.getByRole('checkbox', { name: `Import ${name}` });

describe('ImportPage: file', () => {
  it('previews the chosen file at once and moves focus to the review', async () => {
    const { previews } = serve();
    await openReview();
    expect(previews).toEqual([
      { sourceId: bank1.id, content: 'Data;Descritivo;Valor\n' },
    ]);
    expect(screen.getByRole('heading', { name: '3. Review' })).toHaveFocus();
    expect(screen.getByText('bank.csv')).toBeInTheDocument();
  });

  it('offers active sources only, and waits for one before a file', async () => {
    serve();
    renderPage();
    await screen.findByRole('option', { name: 'Bank 1' });
    expect(screen.queryByRole('option', { name: 'Old bank' })).toBeNull();
    expect(screen.getByLabelText('Choose CSV file')).toBeDisabled();
  });

  it('links to Sources when none is active', async () => {
    serve({ sources: [oldBank] });
    renderPage();
    expect(
      await screen.findByRole('link', { name: /source/i }),
    ).toHaveAttribute('href', '/sources');
    expect(screen.queryByLabelText('Choose CSV file')).toBeNull();
  });

  it('previews again without a mapping when the source changes', async () => {
    const { previews } = serve();
    await openReview();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 2');
    await waitFor(() => expect(previews).toHaveLength(2));
    expect(previews[1]).toEqual({
      sourceId: bank2.id,
      content: 'Data;Descritivo;Valor\n',
    });
    await screen.findByRole('heading', { name: '3. Review' });
    expect(tick('CONTINENTE LISBOA, line 2')).toBeChecked();
  });

  it('ignores the answer of an older preview', async () => {
    let answerFirst = () => {};
    const first = new Promise<void>((resolve) => (answerFirst = resolve));
    const { previews } = serve({
      preview: async ({ sourceId }) => {
        if (sourceId === bank1.id) await first;
        return HttpResponse.json(
          previewOf([row(2, sourceId === bank1.id ? 'OLDER' : 'NEWER', -1000)]),
        );
      },
    });
    renderPage();
    await chooseFile();
    await waitFor(() => expect(previews).toHaveLength(1));
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 2');
    await screen.findByText('NEWER');
    answerFirst();
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(screen.getByText('NEWER')).toBeInTheDocument();
    expect(screen.queryByText('OLDER')).toBeNull();
  });

  it('says why a file was refused, and can try it again', async () => {
    let fail = true;
    serve({
      preview: () =>
        fail
          ? problem(400, 'The request is invalid.', [
              { field: 'content', message: 'has no data rows' },
            ])
          : HttpResponse.json(previewOf(allRows)),
    });
    renderPage();
    await chooseFile();
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The file has no data rows.',
    );
    fail = false;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    await screen.findByRole('heading', { name: '3. Review' });
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('says when the file is too large, without sending it', async () => {
    const { previews } = serve();
    renderPage();
    await screen.findByRole('option', { name: 'Bank 1' });
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 1');
    await upload('big.csv', 'a'.repeat(2 * 1024 * 1024 + 1));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The file is larger than 2 MB.',
    );
    expect(previews).toEqual([]);
  });
});

describe('ImportPage: columns', () => {
  it('opens Columns when no row can be read, with the sample rows', async () => {
    serve({ rows: [errorRow] });
    renderPage();
    await chooseFile();
    expect(
      await screen.findByRole('heading', { name: '2. Columns' }),
    ).toHaveFocus();
    const sample = screen.getByRole('table', { name: 'First rows' });
    expect(
      within(sample).getByRole('columnheader', { name: 'Descritivo' }),
    ).toBeInTheDocument();
    expect(
      within(sample).getByRole('cell', { name: '-34,20' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Line 7: invalid date/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Review rows' })).toBeDisabled();
  });

  it('previews again with the changed column and discards the row edits', async () => {
    const { previews } = serve();
    await openReview();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    await userEvent.selectOptions(
      screen.getByLabelText('Amount column'),
      'Saldo',
    );
    await waitFor(() => expect(previews).toHaveLength(2));
    expect(previews[1]?.mapping).toEqual({ ...mapping, amountColumn: 3 });
    const review = screen.getByRole('button', { name: 'Review rows' });
    await waitFor(() => expect(review).toBeEnabled());
    await userEvent.click(review);
    expect(tick('CONTINENTE LISBOA, line 2')).toBeChecked();
  });

  it('keeps the row edits when the columns did not change', async () => {
    serve();
    await openReview();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    await userEvent.click(screen.getByRole('button', { name: 'Review rows' }));
    expect(tick('CONTINENTE LISBOA, line 2')).not.toBeChecked();
  });

  it('switches to separate debit and credit columns', async () => {
    const { previews } = serve();
    await openReview();
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    await userEvent.selectOptions(screen.getByLabelText('Amounts'), 'split');
    await userEvent.selectOptions(
      await screen.findByLabelText('Debit column'),
      'Saldo',
    );
    await waitFor(() => expect(previews).toHaveLength(3));
    expect(previews[2]?.mapping).toMatchObject({
      debitColumn: 3,
      creditColumn: 3,
    });
    expect(previews[2]?.mapping).not.toHaveProperty('amountColumn');
  });

  it('cannot review rows read with other columns than the ones shown', async () => {
    serve({
      preview: ({ mapping: sent }) =>
        sent
          ? problem(400, 'The request is invalid.', [
              { field: 'content', message: 'has no data rows' },
            ])
          : HttpResponse.json(previewOf(allRows)),
    });
    await openReview();
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    fireEvent.change(screen.getByLabelText('Header line'), {
      target: { value: '9' },
    });
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The file has no data rows.',
    );
    expect(screen.getByLabelText('Header line')).toHaveValue(9);
    expect(screen.getByRole('button', { name: 'Review rows' })).toBeDisabled();
  });
});

describe('ImportPage: review', () => {
  it('ticks new rows only and says what the others are', async () => {
    serve();
    await openReview();
    expect(tick('CONTINENTE LISBOA, line 2')).toBeChecked();
    expect(tick('COMPRA CARDMARKET, line 3')).not.toBeChecked();
    expect(tick('COMPRA CARDMARKET, line 3')).toBeEnabled();
    expect(
      screen.getByText(/Possible duplicate of Tue, 22 Dec 2026 “Singles”/),
    ).toBeInTheDocument();
    expect(tick('CAFE, line 6')).toBeDisabled();
    expect(tick('CAFE, line 6')).not.toBeChecked();
    expect(tick('line 7')).toBeDisabled();
    expect(screen.getByText('invalid date')).toBeInTheDocument();
    expect(importButton()).toHaveTextContent('Import 3 transactions');
  });

  it('sends the ticked rows as previewed, with their edits, in file order', async () => {
    const { commits } = serve();
    await openReview();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.click(tick('COMPRA CARDMARKET, line 3'));
    await userEvent.selectOptions(
      screen.getByLabelText('Category for COMPRA CARDMARKET, line 3'),
      'Transport',
    );
    await userEvent.selectOptions(
      screen.getByLabelText('Type of TRF P/ POUPANCA, line 4'),
      'Transfer',
    );
    expect(
      screen.queryByLabelText('Category for TRF P/ POUPANCA, line 4'),
    ).toBeNull();
    await userEvent.selectOptions(
      screen.getByLabelText('Other source for TRF P/ POUPANCA, line 4'),
      'Bank 2',
    );
    await userEvent.click(importButton());
    await screen.findByRole('heading', { name: '4. Done' });
    expect(commits).toEqual([
      {
        sourceId: bank1.id,
        fileName: 'bank.csv',
        mapping,
        rows: [
          {
            key: 'key-3',
            type: 'expense',
            date: '2026-12-20',
            amount: eur(-1200),
            note: 'COMPRA CARDMARKET',
            categoryId: transport.id,
          },
          {
            key: 'key-4',
            type: 'transfer',
            date: '2026-12-20',
            amount: eur(-20000),
            note: 'TRF P/ POUPANCA',
            otherSourceId: bank2.id,
          },
          {
            key: 'key-5',
            type: 'income',
            date: '2026-12-20',
            amount: eur(150000),
            note: 'ORDENADO',
            categoryId: salary.id,
            incomeKind: 'regular',
          },
        ],
      },
    ]);
  });

  it('adds extra income to the budget only when asked', async () => {
    const { commits } = serve({
      rows: [
        salaryRow,
        row(6, 'PREMIO', 5000, { incomeKind: 'extra' }),
        row(7, '', 100),
      ],
      commit: () => problem(500, 'Try later.'),
    });
    await openReview();
    expect(
      screen.queryByLabelText('Adds to budget: ORDENADO, line 5'),
    ).toBeNull();
    await userEvent.selectOptions(
      screen.getByLabelText('Income kind of ORDENADO, line 5'),
      'Extra',
    );
    const adds = screen.getByRole('checkbox', {
      name: 'Adds to budget: ORDENADO, line 5',
    });
    expect(adds).not.toBeChecked();
    expect(
      screen.getByRole('checkbox', { name: 'Adds to budget: PREMIO, line 6' }),
    ).not.toBeChecked();
    await userEvent.click(importButton());
    await screen.findByRole('alert');
    await userEvent.click(adds);
    await userEvent.click(importButton());
    await waitFor(() => expect(commits).toHaveLength(2));
    expect(commits.map((c) => c.rows.map((r) => r.addsToBudget))).toEqual([
      [false, false, undefined],
      [true, false, undefined],
    ]);
    expect(commits[0]?.rows[2]).not.toHaveProperty('note');
  });

  it('offers only what fits the row', async () => {
    serve();
    await openReview();
    const options = (label: string) =>
      within(screen.getByLabelText(label))
        .getAllByRole('option')
        .map((o) => o.textContent);
    expect(options('Type of CONTINENTE LISBOA, line 2')).toEqual([
      'Expense',
      'Transfer',
    ]);
    expect(options('Type of ORDENADO, line 5')).toEqual(['Income', 'Transfer']);
    expect(options('Category for CONTINENTE LISBOA, line 2')).toEqual([
      'Food',
      'Transport',
    ]);
    expect(options('Category for ORDENADO, line 5')).toEqual(['Salary']);
    await userEvent.selectOptions(
      screen.getByLabelText('Type of CONTINENTE LISBOA, line 2'),
      'Transfer',
    );
    expect(options('Other source for CONTINENTE LISBOA, line 2')).toEqual([
      'Choose a source',
      'Bank 2',
    ]);
  });

  it('restores the suggested category when a transfer becomes an expense again', async () => {
    serve();
    await openReview();
    const type = screen.getByLabelText('Type of CONTINENTE LISBOA, line 2');
    const category = 'Category for CONTINENTE LISBOA, line 2';
    await userEvent.selectOptions(screen.getByLabelText(category), 'Transport');
    await userEvent.selectOptions(type, 'Transfer');
    await userEvent.selectOptions(type, 'Expense');
    expect(screen.getByLabelText(category)).toHaveDisplayValue('Food');
  });

  it('blocks a ticked transfer without its other source', async () => {
    serve();
    await openReview();
    await userEvent.selectOptions(
      screen.getByLabelText('Type of TRF P/ POUPANCA, line 4'),
      'Transfer',
    );
    expect(importButton()).toBeDisabled();
    expect(
      screen.getByText('Choose the other source of the transfer on line 4.'),
    ).toBeInTheDocument();
    await userEvent.click(tick('TRF P/ POUPANCA, line 4'));
    expect(importButton()).toBeEnabled();
    await userEvent.click(tick('TRF P/ POUPANCA, line 4'));
    await userEvent.selectOptions(
      screen.getByLabelText('Other source for TRF P/ POUPANCA, line 4'),
      'Bank 2',
    );
    expect(importButton()).toBeEnabled();
  });

  it('counts the ticked rows and is disabled at 0 and while sending', async () => {
    let answer = () => {};
    const wait = new Promise<void>((resolve) => (answer = resolve));
    const { commits } = serve({
      rows: [groceriesRow],
      commit: async () => {
        await wait;
        return HttpResponse.json(
          { importId: 'new-1', imported: 1, skipped: 0 },
          { status: 201 },
        );
      },
    });
    await openReview();
    expect(importButton()).toHaveTextContent('Import 1 transaction');
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    expect(importButton()).toHaveTextContent('Import 0 transactions');
    expect(importButton()).toBeDisabled();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.dblClick(importButton());
    expect(screen.getByRole('button', { name: 'Importing…' })).toBeDisabled();
    expect(tick('CONTINENTE LISBOA, line 2')).toBeDisabled();
    expect(screen.getByLabelText('Source')).toBeDisabled();
    answer();
    await screen.findByRole('heading', { name: '4. Done' });
    expect(commits).toHaveLength(1);
  });

  it('sets a category on the ticked rows of its type', async () => {
    const { commits } = serve();
    await openReview();
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.selectOptions(
      screen.getByLabelText('Category for ticked rows'),
      'Transport',
    );
    await userEvent.click(
      screen.getByRole('button', { name: 'Apply to 1 row' }),
    );
    await userEvent.click(tick('CONTINENTE LISBOA, line 2'));
    await userEvent.click(importButton());
    await waitFor(() => expect(commits).toHaveLength(1));
    expect(commits[0]?.rows.map((r) => r.categoryId)).toEqual([
      food.id,
      transport.id,
      salary.id,
    ]);
  });

  it('filters by status without unticking the hidden rows', async () => {
    serve();
    await openReview();
    await userEvent.selectOptions(screen.getByLabelText('Show'), 'error');
    expect(screen.queryByText('CONTINENTE LISBOA')).toBeNull();
    expect(screen.getByText('invalid date')).toBeInTheDocument();
    expect(importButton()).toHaveTextContent('Import 3 transactions');
  });

  it('shows 100 rows at a time and imports the ones not shown too', async () => {
    const { commits } = serve({
      rows: Array.from({ length: 150 }, (_, i) =>
        row(i + 2, `ROW ${i}`, -100 - i),
      ),
    });
    await openReview();
    const list = screen.getByRole('list', { name: 'Rows' });
    expect(within(list).getAllByRole('listitem')).toHaveLength(100);
    await userEvent.click(importButton());
    await waitFor(() => expect(commits[0]?.rows).toHaveLength(150));
  });

  it('shows the rest with Show more and moves focus to the first of them', async () => {
    serve({
      rows: Array.from({ length: 150 }, (_, i) =>
        row(i + 2, `ROW ${i}`, -100 - i),
      ),
    });
    await openReview();
    await userEvent.click(screen.getByRole('button', { name: 'Show more' }));
    const items = within(
      screen.getByRole('list', { name: 'Rows' }),
    ).getAllByRole('listitem');
    expect(items).toHaveLength(150);
    expect(items[100]).toHaveFocus();
    expect(screen.queryByRole('button', { name: 'Show more' })).toBeNull();
  });

  it.each([
    [
      'a field of a row',
      () =>
        problem(400, 'The request is invalid.', [
          { field: 'rows[1].categoryId', message: 'does not exist' },
        ]),
      'Line 4: the category does not exist.',
    ],
    [
      'a whole row',
      () => problem(409, 'rows[1]: The category is archived.'),
      'Line 4: The category is archived.',
    ],
  ])(
    'names the file line when the server refuses %s, and keeps the edits',
    async (_, refuse, message) => {
      let fail = true;
      const { commits } = serve({
        commit: () =>
          fail
            ? refuse()
            : HttpResponse.json(
                { importId: 'new-1', imported: 3, skipped: 0 },
                { status: 201 },
              ),
      });
      await openReview();
      await userEvent.selectOptions(
        screen.getByLabelText('Category for CONTINENTE LISBOA, line 2'),
        'Transport',
      );
      await userEvent.click(importButton());
      expect(await screen.findByRole('alert')).toHaveTextContent(message);
      expect(
        screen.getByLabelText('Category for CONTINENTE LISBOA, line 2'),
      ).toHaveDisplayValue('Transport');
      fail = false;
      await userEvent.click(importButton());
      await screen.findByRole('heading', { name: '4. Done' });
      expect(commits[1]).toEqual(commits[0]);
    },
  );
});

describe('ImportPage: done', () => {
  async function finish() {
    await openReview();
    await userEvent.click(importButton());
    expect(
      await screen.findByRole('heading', { name: '4. Done' }),
    ).toHaveFocus();
  }

  it('shows the counts and reconciles against the new balance', async () => {
    serve({
      commit: () =>
        HttpResponse.json(
          { importId: 'new-1', imported: 2, skipped: 1 },
          { status: 201 },
        ),
    });
    await openReview();
    await userEvent.click(importButton());
    expect(
      await screen.findByText(/2 transactions imported/),
    ).toHaveTextContent(/1 row was already imported/);
    await userEvent.click(
      screen.getByRole('button', { name: 'Reconcile balance' }),
    );
    expect(
      await screen.findByRole('dialog', { name: 'Reconcile Bank 1' }),
    ).toHaveTextContent(/777,00/);
  });

  it('undoes the import after a confirmation', async () => {
    const { undone } = serve();
    await finish();
    await userEvent.click(screen.getByRole('button', { name: 'Undo import' }));
    const dialog = await screen.findByRole('dialog', { name: 'Undo import?' });
    expect(dialog).toHaveTextContent(/edited/);
    expect(undone).toEqual([]);
    await userEvent.click(
      within(dialog).getByRole('button', { name: 'Undo import' }),
    );
    expect(
      await screen.findByText('The import was undone.'),
    ).toBeInTheDocument();
    expect(undone).toEqual(['new-1']);
    expect(screen.queryByRole('button', { name: 'Undo import' })).toBeNull();
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: '4. Done' })).toHaveFocus(),
    );
  });

  it('has nothing to undo when every row was already imported', async () => {
    serve({
      commit: () => HttpResponse.json({ imported: 0, skipped: 3 }),
    });
    await finish();
    expect(screen.getByText(/0 transactions imported/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Undo import' })).toBeNull();
  });

  it('starts over with another file', async () => {
    serve();
    await finish();
    await userEvent.click(
      screen.getByRole('button', { name: 'Import another file' }),
    );
    expect(screen.getByRole('heading', { name: '1. File' })).toHaveFocus();
    expect(screen.queryByText('bank.csv')).toBeNull();
    await upload('next.csv');
    await screen.findByRole('heading', { name: '3. Review' });
    expect(screen.getByText('next.csv')).toBeInTheDocument();
  });
});

describe('ImportPage: past imports', () => {
  it('lists them and undoes one after a confirmation', async () => {
    const { undone } = serve({ imports: [past] });
    renderPage();
    const item = await screen.findByRole('listitem');
    expect(item).toHaveTextContent('november.csv');
    await waitFor(() => expect(item).toHaveTextContent('Old bank'));
    expect(item).toHaveTextContent('Tue, 1 Dec 2026');
    expect(item).toHaveTextContent('12 transactions');
    await userEvent.click(
      within(item).getByRole('button', {
        name: 'Undo import of november.csv, Tue, 1 Dec 2026',
      }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Undo import?' });
    expect(dialog).toHaveTextContent(/12 transactions.*edited/);
    await userEvent.click(
      within(dialog).getByRole('button', { name: 'Undo import' }),
    );
    expect(await screen.findByText('No imports yet.')).toBeInTheDocument();
    expect(undone).toEqual(['past-1']);
    await waitFor(() =>
      expect(
        screen.getByRole('heading', { name: 'Past imports' }),
      ).toHaveFocus(),
    );
  });

  it('shows why an import cannot be undone and keeps it', async () => {
    serve({ imports: [past] });
    server.use(
      http.delete(`${API}/imports/:id`, () =>
        problem(409, 'The source is archived.'),
      ),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: /^Undo import of/ }),
    );
    await userEvent.click(
      within(await screen.findByRole('dialog')).getByRole('button', {
        name: 'Undo import',
      }),
    );
    expect(
      await screen.findByText('The source is archived.'),
    ).toBeInTheDocument();
    expect(screen.getByText('november.csv')).toBeInTheDocument();
  });

  it('ignores a second click while an import is being undone', async () => {
    let answer = () => {};
    const wait = new Promise<void>((resolve) => (answer = resolve));
    serve({ imports: [past] });
    let calls = 0;
    server.use(
      http.delete(`${API}/imports/:id`, async () => {
        calls++;
        await wait;
        return problem(409, 'The source is archived.');
      }),
    );
    renderPage();
    const open = await screen.findByRole('button', { name: /^Undo import of/ });
    await userEvent.click(open);
    const dialog = await screen.findByRole('dialog');
    const confirm = within(dialog).getByRole('button', { name: 'Undo import' });
    await userEvent.dblClick(confirm);
    expect(confirm).toBeDisabled();
    await userEvent.keyboard('{Escape}');
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    answer();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(calls).toBe(1);
    await waitFor(() => expect(open).toHaveFocus());
  });
});

describe('ImportPage: lists that are missing or out of date', () => {
  const categoryList = (items: Schemas['Category'][]) =>
    http.get(`${API}/categories`, () => HttpResponse.json({ items }));

  async function reviewOnly() {
    renderPage();
    await chooseFile();
    await screen.findByRole('heading', { name: '3. Review' });
  }

  it('waits for the categories', async () => {
    let answer = () => {};
    const wait = new Promise<void>((resolve) => (answer = resolve));
    serve();
    server.use(
      http.get(`${API}/categories`, async () => {
        await wait;
        return HttpResponse.json({ items: [food, salary] });
      }),
    );
    await reviewOnly();
    expect(screen.getByText('Loading categories…')).toBeInTheDocument();
    expect(importButton()).toBeDisabled();
    answer();
    await waitFor(() => expect(importButton()).toBeEnabled());
    expect(screen.queryByText('Loading categories…')).toBeNull();
  });

  it('retries the categories after a failure', async () => {
    serve();
    server.use(
      http.get(`${API}/categories`, () => problem(500, 'No categories today.')),
    );
    await reviewOnly();
    expect(await screen.findByText('No categories today.')).toBeInTheDocument();
    expect(importButton()).toBeDisabled();
    server.use(categoryList([food, salary]));
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    await waitFor(() => expect(importButton()).toBeEnabled());
    expect(screen.queryByText('No categories today.')).toBeNull();
  });

  it('retries the sources after a failure', async () => {
    serve();
    server.use(
      http.get(`${API}/sources`, () => problem(500, 'No sources today.')),
    );
    renderPage();
    expect(await screen.findByText('No sources today.')).toBeInTheDocument();
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(
      await screen.findByRole('option', { name: 'Bank 1' }),
    ).toBeInTheDocument();
  });

  it('blocks ticked rows whose suggested category is not offered', async () => {
    const { commits } = serve({
      rows: [
        groceriesRow,
        row(3, 'CINEMA', -900, { categoryId: oldCategory.id }),
        row(4, 'WRONG TYPE', -800, { categoryId: salary.id }),
      ],
    });
    await openReview();
    expect(
      screen.getByText('Choose a category for the rows on lines 3, 4.'),
    ).toBeInTheDocument();
    expect(importButton()).toBeDisabled();
    await userEvent.click(tick('WRONG TYPE, line 4'));
    await userEvent.selectOptions(
      screen.getByLabelText('Category for CINEMA, line 3'),
      'Transport',
    );
    await userEvent.click(importButton());
    await waitFor(() => expect(commits).toHaveLength(1));
    expect(commits[0]?.rows.map((r) => r.categoryId)).toEqual([
      food.id,
      transport.id,
    ]);
  });

  it('refreshes the lists after a conflict, keeps the edits and names the rows', async () => {
    const { commits } = serve({
      commit: () => problem(409, 'The source is archived.'),
    });
    await openReview();
    await userEvent.selectOptions(
      screen.getByLabelText('Category for CONTINENTE LISBOA, line 2'),
      'Transport',
    );
    await userEvent.selectOptions(
      screen.getByLabelText('Type of TRF P/ POUPANCA, line 4'),
      'Transfer',
    );
    await userEvent.selectOptions(
      screen.getByLabelText('Other source for TRF P/ POUPANCA, line 4'),
      'Bank 2',
    );
    await userEvent.click(tick('COMPRA CARDMARKET, line 3'));
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
      categoryList([transport, salary]),
    );
    await userEvent.click(importButton());
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The source is archived.',
    );
    expect(
      await screen.findByText(
        /Choose the other source of the transfer on line 4\./,
      ),
    ).toBeInTheDocument();
    expect(
      await screen.findByText(/Choose a category for the row on line 3\./),
    ).toBeInTheDocument();
    expect(importButton()).toHaveTextContent('Import 4 transactions');
    expect(importButton()).toBeDisabled();
    expect(
      screen.getByLabelText('Category for CONTINENTE LISBOA, line 2'),
    ).toHaveDisplayValue('Transport');
    expect(commits).toHaveLength(1);
  });

  it.each([
    ['another one is left', [bank2]],
    ['none is left', []],
  ])(
    'shows that the chosen source is gone when %s, and blocks Import',
    async (_, left) => {
      serve({ commit: () => problem(409, 'The source is archived.') });
      await openReview();
      server.use(
        http.get(`${API}/sources`, () => HttpResponse.json({ items: left })),
      );
      await userEvent.click(importButton());
      await waitFor(() =>
        expect(screen.getByLabelText('Source')).toHaveDisplayValue(
          'Source no longer available',
        ),
      );
      expect(importButton()).toBeDisabled();
      expect(screen.getByLabelText('Choose CSV file')).toBeDisabled();
      expect(
        screen.getByText('Choose another source to import into.'),
      ).toBeInTheDocument();
    },
  );

  it('imports into the source picked instead of the one that is gone', async () => {
    let refuse = true;
    const { commits } = serve({
      commit: () =>
        refuse
          ? problem(409, 'The source is archived.')
          : HttpResponse.json(
              { importId: 'new-1', imported: 3, skipped: 0 },
              { status: 201 },
            ),
    });
    await openReview();
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank2] })),
    );
    await userEvent.click(importButton());
    await screen.findByText('Choose another source to import into.');
    refuse = false;
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 2');
    await screen.findByRole('heading', { name: '3. Review' });
    await userEvent.click(importButton());
    await screen.findByRole('heading', { name: '4. Done' });
    expect(commits[1]?.sourceId).toBe(bank2.id);
  });
});

describe('ImportPage: focus', () => {
  it('stays on Source when the source changes', async () => {
    serve();
    await openReview();
    const source = screen.getByLabelText('Source');
    await userEvent.selectOptions(source, 'Bank 2');
    await screen.findByRole('heading', { name: '3. Review' });
    expect(source).toHaveFocus();
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    expect(screen.getByRole('heading', { name: '2. Columns' })).toHaveFocus();
  });

  it('moves to the message of a refused import', async () => {
    serve({ commit: () => problem(500, 'Try later.') });
    await openReview();
    importButton().focus();
    await userEvent.keyboard('{Enter}');
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Try later.');
    await waitFor(() => expect(document.activeElement).toContainElement(alert));
    expect(document.body).not.toHaveFocus();
  });

  it('moves to the review after the columns, not to an old message', async () => {
    serve({ commit: () => problem(500, 'Try later.') });
    await openReview();
    await userEvent.click(importButton());
    await screen.findByRole('alert');
    await userEvent.click(screen.getByRole('button', { name: 'Edit columns' }));
    await userEvent.click(screen.getByRole('button', { name: 'Review rows' }));
    expect(screen.getByRole('heading', { name: '3. Review' })).toHaveFocus();
    await userEvent.click(importButton());
    await waitFor(() =>
      expect(document.activeElement).toContainElement(
        screen.getByRole('alert'),
      ),
    );
  });
});

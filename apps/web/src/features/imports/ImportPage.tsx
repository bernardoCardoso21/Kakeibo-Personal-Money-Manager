import type { Schemas } from '@kakeibo/api-client';
import {
  useCategories,
  useCreateImport,
  usePreviewImport,
  useSources,
} from '@kakeibo/shared';
import { Link } from '@tanstack/react-router';
import { useCallback, useMemo, useRef, useState } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { EmptyState, PageHeader } from '@/components/page';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Field } from '@/components/ui/field';
import { NativeSelect } from '@/components/ui/input';
import { readCsvFile } from '@/lib/readCsvFile';
import { cn } from '@/lib/utils';
import { ImportDone } from './ImportDone';
import { importErrorMessage } from './importErrors';
import {
  isRead,
  tickedRows,
  toImportRow,
  type Edits,
  type RowEdit,
  type Ticks,
} from './importRows';
import { MappingForm } from './MappingForm';
import { PastImports } from './PastImports';
import { ReviewTable } from './ReviewTable';
import { StepHeading } from './StepHeading';

type Mapping = Schemas['CsvMapping'];

interface CsvFile {
  name: string;
  text: string;
}

export function ImportPage() {
  const sources = useSources();
  const categories = useCategories();
  const previewImport = usePreviewImport();
  const createImport = useCreateImport();

  const [chosenSource, setChosenSource] = useState('');
  const [file, setFile] = useState<CsvFile | null>(null);
  const [preview, setPreview] = useState<Schemas['ImportPreview'] | null>(null);
  const [mapping, setMapping] = useState<Mapping | null>(null);
  const [step, setStep] = useState<'columns' | 'review'>('review');
  const [ticks, setTicks] = useState<Ticks>({});
  const [edits, setEdits] = useState<Edits>({});
  const [reading, setReading] = useState(false);
  const [readError, setReadError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const [sendError, setSendError] = useState<string | null>(null);
  const [result, setResult] = useState<Schemas['ImportResult'] | null>(null);
  const [restarted, setRestarted] = useState(false);
  const latest = useRef(0);

  const active = sources.data;
  const sourceId =
    chosenSource || (active?.length === 1 ? (active[0]?.id ?? '') : '');

  const choices = useMemo(
    () => ({
      categories: {
        expense: (categories.data ?? []).filter((c) => c.kind === 'expense'),
        income: (categories.data ?? []).filter((c) => c.kind === 'income'),
      },
      otherSources: (active ?? []).filter((s) => s.id !== sourceId),
    }),
    [categories.data, active, sourceId],
  );

  // Runs `read` unless a newer read starts first, whose answer then wins.
  async function readLatest(read: (isLatest: () => boolean) => Promise<void>) {
    const id = ++latest.current;
    const isLatest = () => id === latest.current;
    setReading(true);
    setReadError(null);
    try {
      await read(isLatest);
    } catch (error) {
      if (isLatest()) setReadError(importErrorMessage(error));
    } finally {
      if (isLatest()) setReading(false);
    }
  }

  async function requestPreview(
    source: string,
    content: string,
    requested: Mapping | undefined,
    isLatest: () => boolean,
  ) {
    const next = await previewImport.mutateAsync({
      sourceId: source,
      content,
      mapping: requested,
    });
    if (!isLatest()) return;
    setPreview(next);
    setMapping(next.mapping);
    setTicks({});
    setEdits({});
    setSendError(null);
    if (!requested) setStep(next.rows.some(isRead) ? 'review' : 'columns');
  }

  function clearPreview() {
    setPreview(null);
    setMapping(null);
  }

  function chooseFile(chosen: File) {
    setChosenSource(sourceId);
    setFile(null);
    clearPreview();
    void readLatest(async (isLatest) => {
      let text: string;
      try {
        text = await readCsvFile(chosen);
      } catch (error) {
        if (isLatest())
          setReadError(
            error instanceof Error ? error.message : errorMessage(error),
          );
        return;
      }
      if (!isLatest()) return;
      setFile({ name: chosen.name, text });
      await requestPreview(sourceId, text, undefined, isLatest);
    });
  }

  function changeSource(next: string) {
    setChosenSource(next);
    if (!file) return;
    clearPreview();
    void readLatest((isLatest) =>
      requestPreview(next, file.text, undefined, isLatest),
    );
  }

  function previewWith(next: Mapping | null) {
    if (!file) return;
    setMapping(next);
    void readLatest((isLatest) =>
      requestPreview(sourceId, file.text, next ?? undefined, isLatest),
    );
  }

  const onTick = useCallback(
    (index: number, ticked: boolean) =>
      setTicks((all) => ({ ...all, [index]: ticked })),
    [],
  );
  const onEdit = useCallback(
    (index: number, edit: RowEdit) =>
      setEdits((all) => ({ ...all, [index]: edit })),
    [],
  );
  const onBulkCategory = (indexes: number[], categoryId: string) =>
    setEdits((all) => ({
      ...all,
      ...Object.fromEntries(
        indexes.map((i) => [i, { ...all[i], categoryId }] as const),
      ),
    }));

  async function send() {
    if (!file || !preview || !mapping) return;
    const ticked = tickedRows(preview.rows, ticks);
    setSending(true);
    setSendError(null);
    try {
      setResult(
        await createImport.mutateAsync({
          sourceId,
          fileName: file.name,
          mapping,
          rows: ticked.map(({ row, index }) => toImportRow(row, edits[index])),
        }),
      );
    } catch (error) {
      setSendError(
        importErrorMessage(
          error,
          ticked.map(({ row }) => row.line),
        ),
      );
    } finally {
      setSending(false);
    }
  }

  function restart() {
    setFile(null);
    clearPreview();
    setTicks({});
    setEdits({});
    setResult(null);
    setRestarted(true);
  }

  const header = (
    <PageHeader
      title="Import transactions"
      description="Read a CSV file from your bank or platform, check its rows, and add them to a source."
    />
  );

  if (result && file) {
    return (
      <>
        {header}
        <ImportDone
          result={result}
          fileName={file.name}
          sourceId={sourceId}
          onRestart={restart}
        />
      </>
    );
  }

  return (
    <>
      {header}
      {sources.isPending ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : !active ? (
        <FormError message={errorMessage(sources.error)} />
      ) : active.length === 0 ? (
        <EmptyState title="No active source">
          <Link to="/sources" className="font-medium text-primary underline">
            Add or unarchive a source
          </Link>{' '}
          to import transactions into it.
        </EmptyState>
      ) : (
        <div className="grid gap-4">
          <section aria-labelledby="file-heading">
            <Card>
              <CardContent>
                <fieldset disabled={sending} className="grid min-w-0 gap-4">
                  <StepHeading id="file-heading" focusOnMount={restarted}>
                    1. File
                  </StepHeading>
                  <div className="grid items-end gap-4 sm:grid-cols-2">
                    <Field label="Source" htmlFor="import-source">
                      <NativeSelect
                        id="import-source"
                        value={sourceId}
                        disabled={reading && !file}
                        onChange={(e) => changeSource(e.target.value)}
                      >
                        <option value="" disabled>
                          Choose a source
                        </option>
                        {active.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.name}
                          </option>
                        ))}
                      </NativeSelect>
                    </Field>
                    <div className="relative flex min-w-0 items-center gap-3">
                      <input
                        id="import-file"
                        type="file"
                        accept=".csv,.txt,text/csv"
                        className="peer sr-only"
                        disabled={!sourceId}
                        onChange={(e) => {
                          const chosen = e.target.files?.[0];
                          if (chosen) chooseFile(chosen);
                          // Lets the same file be chosen again after it was changed.
                          e.target.value = '';
                        }}
                      />
                      <label
                        htmlFor="import-file"
                        className={cn(
                          buttonVariants({ variant: 'outline' }),
                          'cursor-pointer peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-ring peer-disabled:pointer-events-none peer-disabled:opacity-50',
                        )}
                      >
                        Choose CSV file
                      </label>
                      {file ? (
                        <span className="min-w-0 text-sm break-words">
                          {file.name}
                        </span>
                      ) : null}
                    </div>
                  </div>
                  {!preview && reading ? (
                    <p role="status" className="text-sm text-muted-foreground">
                      Reading the file…
                    </p>
                  ) : null}
                  {!preview && readError ? (
                    <div className="grid justify-items-start gap-3">
                      <FormError message={readError} />
                      {file ? (
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => previewWith(null)}
                        >
                          Try again
                        </Button>
                      ) : null}
                    </div>
                  ) : null}
                </fieldset>
              </CardContent>
            </Card>
          </section>
          {categories.isError ? (
            <FormError message={errorMessage(categories.error)} />
          ) : null}
          {preview && mapping && step === 'columns' ? (
            <MappingForm
              mapping={mapping}
              preview={preview}
              reading={reading}
              error={readError}
              onChange={previewWith}
              onRetry={() => previewWith(mapping)}
              onReview={() => setStep('review')}
            />
          ) : null}
          {preview && step === 'review' ? (
            <ReviewTable
              rows={preview.rows}
              ticks={ticks}
              edits={edits}
              choices={choices}
              sending={sending}
              error={sendError}
              onTick={onTick}
              onEdit={onEdit}
              onBulkCategory={onBulkCategory}
              onEditColumns={() => setStep('columns')}
              onImport={() => void send()}
            />
          ) : null}
        </div>
      )}
      {preview ? null : <PastImports />}
    </>
  );
}

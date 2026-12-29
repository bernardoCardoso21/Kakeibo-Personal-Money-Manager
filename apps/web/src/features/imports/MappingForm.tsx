import type { Schemas } from '@kakeibo/api-client';
import { FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Field } from '@/components/ui/field';
import { Input, NativeSelect } from '@/components/ui/input';
import { count, isRead } from './importRows';
import { StepHeading } from './StepHeading';

type Mapping = Schemas['CsvMapping'];

export function MappingForm({
  mapping,
  preview,
  reading,
  error,
  onChange,
  onRetry,
  onReview,
}: {
  mapping: Mapping;
  preview: Schemas['ImportPreview'];
  reading: boolean;
  error: string | null;
  onChange: (mapping: Mapping) => void;
  onRetry: () => void;
  onReview: () => void;
}) {
  const { columns, sample, rows } = preview;
  const read = rows.filter(isRead).length;
  const firstError = rows.find((row) => !isRead(row));
  const split = mapping.amountColumn === undefined;

  function changeAmounts(toSplit: boolean) {
    const { amountColumn = 0, debitColumn = 0, ...rest } = mapping;
    if (toSplit === split) return;
    onChange(
      toSplit
        ? {
            ...rest,
            debitColumn: amountColumn,
            creditColumn: Math.min(amountColumn + 1, columns.length - 1),
          }
        : { ...rest, creditColumn: undefined, amountColumn: debitColumn },
    );
  }

  const column = (
    label: string,
    key:
      | 'dateColumn'
      | 'descriptionColumn'
      | 'amountColumn'
      | 'debitColumn'
      | 'creditColumn',
  ) => (
    <ColumnSelect
      id={`mapping-${key}`}
      label={label}
      columns={columns}
      value={mapping[key] ?? 0}
      onChange={(value) => onChange({ ...mapping, [key]: value })}
    />
  );

  return (
    <section aria-labelledby="columns-heading">
      <Card>
        <CardContent className="grid gap-4">
          <div>
            <StepHeading id="columns-heading">2. Columns</StepHeading>
            <p className="mt-1 text-sm text-muted-foreground">
              Changing a column reads the file again and discards the changes
              you made to its rows.
            </p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {column('Date column', 'dateColumn')}
            <Field label="Date format" htmlFor="mapping-date-format">
              <NativeSelect
                id="mapping-date-format"
                value={mapping.dateFormat}
                onChange={(e) =>
                  onChange({
                    ...mapping,
                    dateFormat: e.target.value as Mapping['dateFormat'],
                  })
                }
              >
                <option value="dmy">dd-mm-yyyy</option>
                <option value="mdy">mm-dd-yyyy</option>
                <option value="ymd">yyyy-mm-dd</option>
              </NativeSelect>
            </Field>
            {column('Description column', 'descriptionColumn')}
            <Field label="Amounts" htmlFor="mapping-amounts">
              <NativeSelect
                id="mapping-amounts"
                value={split ? 'split' : 'single'}
                onChange={(e) => changeAmounts(e.target.value === 'split')}
              >
                <option value="single">One column with a sign</option>
                <option value="split">Separate debit and credit</option>
              </NativeSelect>
            </Field>
            {split ? (
              <>
                {column('Debit column', 'debitColumn')}
                {column('Credit column', 'creditColumn')}
              </>
            ) : (
              column('Amount column', 'amountColumn')
            )}
            <Field label="Number format" htmlFor="mapping-decimal">
              <NativeSelect
                id="mapping-decimal"
                value={mapping.decimalSeparator}
                onChange={(e) =>
                  onChange({
                    ...mapping,
                    decimalSeparator: e.target
                      .value as Mapping['decimalSeparator'],
                  })
                }
              >
                <option value=",">1.234,56</option>
                <option value=".">1,234.56</option>
              </NativeSelect>
            </Field>
            <Field label="Delimiter" htmlFor="mapping-delimiter">
              <NativeSelect
                id="mapping-delimiter"
                value={mapping.delimiter}
                onChange={(e) =>
                  onChange({ ...mapping, delimiter: e.target.value })
                }
              >
                <option value=";">Semicolon ( ; )</option>
                <option value=",">Comma ( , )</option>
                <option value={'\t'}>Tab</option>
              </NativeSelect>
            </Field>
            <Field
              label="Header line"
              htmlFor="mapping-header"
              hint="The line with the column names, or 0 if there is none."
            >
              <Input
                id="mapping-header"
                type="number"
                min={0}
                step={1}
                defaultValue={mapping.headerLine}
                onChange={(e) => {
                  const headerLine = e.target.valueAsNumber;
                  if (Number.isSafeInteger(headerLine) && headerLine >= 0)
                    onChange({ ...mapping, headerLine });
                }}
                onBlur={(e) => {
                  e.target.value = String(mapping.headerLine);
                }}
              />
            </Field>
          </div>

          <div
            role="region"
            aria-label="Sample of the file"
            tabIndex={0}
            className="overflow-x-auto rounded-md border"
          >
            <table aria-label="First rows" className="w-full text-left text-sm">
              <thead className="border-b bg-muted text-muted-foreground">
                <tr>
                  {columns.map((name, i) => (
                    <th
                      key={i}
                      scope="col"
                      className="px-3 py-2 font-medium whitespace-nowrap"
                    >
                      {name}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y">
                {sample.map((cells, i) => (
                  <tr key={i}>
                    {columns.map((_, j) => (
                      <td key={j} className="px-3 py-2 whitespace-nowrap">
                        {cells[j]}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {error ? (
            <div className="grid justify-items-start gap-3">
              <FormError message={error} />
              <Button size="sm" variant="outline" onClick={onRetry}>
                Try again
              </Button>
            </div>
          ) : (
            <p role="status" className="text-sm text-muted-foreground">
              {reading ? (
                'Reading the file…'
              ) : (
                <>
                  {read} of {count(rows.length, 'row')} can be imported.
                  {firstError
                    ? ` Line ${firstError.line}: ${firstError.error}.`
                    : ''}
                </>
              )}
            </p>
          )}
          <div className="flex justify-end">
            <Button
              disabled={reading || !!error || read === 0}
              onClick={onReview}
            >
              Review rows
            </Button>
          </div>
        </CardContent>
      </Card>
    </section>
  );
}

function ColumnSelect({
  id,
  label,
  columns,
  value,
  onChange,
}: {
  id: string;
  label: string;
  columns: string[];
  value: number;
  onChange: (value: number) => void;
}) {
  return (
    <Field label={label} htmlFor={id}>
      <NativeSelect
        id={id}
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
      >
        {columns.map((name, i) => (
          <option key={i} value={i}>
            {columns.indexOf(name) === columns.lastIndexOf(name)
              ? name
              : `${name} (column ${i + 1})`}
          </option>
        ))}
        {value >= columns.length ? (
          <option value={value}>Column {value + 1} (not in the file)</option>
        ) : null}
      </NativeSelect>
    </Field>
  );
}

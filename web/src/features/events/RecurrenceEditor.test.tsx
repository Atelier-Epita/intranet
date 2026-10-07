import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderWithI18n } from '../../test/render';
import { RecurrenceEditor } from './RecurrenceEditor';
import { NO_RECURRENCE, type RecurrenceValues } from './rrule';

function Harness(props: {
  start?: string;
  allDay?: boolean;
  onValue: (v: RecurrenceValues) => void;
}) {
  const [value, setValue] = useState(NO_RECURRENCE);
  return (
    <RecurrenceEditor
      value={value}
      onChange={(v) => {
        setValue(v);
        props.onValue(v);
      }}
      start={props.start ?? '2026-10-08T18:00'}
      allDay={props.allDay ?? false}
      timeZone="Europe/Paris"
      errors={{ count: 'invalid' }}
    />
  );
}

describe('RecurrenceEditor', () => {
  it('edits a weekly rule with an end and exceptions', async () => {
    const onValue = vi.fn();
    renderWithI18n(<Harness onValue={onValue} />);
    expect(screen.getByRole('status')).toHaveTextContent('Ne se répète pas');
    expect(screen.queryByText('Exceptions')).not.toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Répétition'), { target: { value: 'weekly' } });
    fireEvent.change(screen.getByLabelText('Toutes les … semaines'), { target: { value: '2' } });
    await userEvent.click(screen.getByLabelText('mardi'));
    await userEvent.click(screen.getByLabelText('jeudi'));
    await userEvent.click(screen.getByLabelText('jeudi'));
    fireEvent.change(screen.getByLabelText('Fin de la répétition'), { target: { value: 'count' } });
    fireEvent.change(screen.getByLabelText("Nombre d'occurrences"), { target: { value: '4' } });
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Toutes les 2 semaines le mardi, 4 fois');
    fireEvent.change(screen.getByLabelText('Fin de la répétition'), { target: { value: 'until' } });
    fireEvent.change(screen.getByLabelText("Jusqu'au (inclus)"), {
      target: { value: '2026-12-31' },
    });

    expect(screen.getByText('Aucune exception.')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Date à exclure'), { target: { value: '2026-10-20' } });
    await userEvent.click(screen.getByRole('button', { name: 'Exclure' }));
    fireEvent.change(screen.getByLabelText('Date à exclure'), { target: { value: '2026-10-20' } });
    await userEvent.click(screen.getByRole('button', { name: 'Exclure' }));
    fireEvent.change(screen.getByLabelText('Date à exclure'), { target: { value: '2026-10-13' } });
    await userEvent.click(screen.getByRole('button', { name: 'Exclure' }));
    const last = onValue.mock.calls.at(-1)?.[0] as RecurrenceValues;
    expect(last).toMatchObject({
      freq: 'weekly',
      interval: '2',
      byDay: ['TU'],
      end: 'until',
      until: '2026-12-31',
      exdates: ['2026-10-13T18:00:00+02:00', '2026-10-20T18:00:00+02:00'],
    });
    await userEvent.click(
      screen.getAllByRole('button', { name: /Retirer l'exception/ })[0] as HTMLElement,
    );
    expect((onValue.mock.lastCall?.[0] as RecurrenceValues | undefined)?.exdates).toEqual([
      '2026-10-20T18:00:00+02:00',
    ]);
  });

  it('edits a custom rule and all-day exceptions', async () => {
    const onValue = vi.fn();
    renderWithI18n(<Harness onValue={onValue} allDay start="2026-10-08" />, 'en');
    fireEvent.change(screen.getByLabelText('Repeat'), { target: { value: 'custom' } });
    await userEvent.type(screen.getByLabelText(/^RRULE/), 'FREQ=YEARLY');
    expect(screen.getByRole('status')).toHaveTextContent('Custom rule: FREQ=YEARLY');
    fireEvent.change(screen.getByLabelText('Date to exclude'), { target: { value: '2027-10-08' } });
    await userEvent.click(screen.getByRole('button', { name: 'Exclude' }));
    expect((onValue.mock.lastCall?.[0] as RecurrenceValues | undefined)?.exdates).toEqual([
      '2027-10-08T00:00:00+02:00',
    ]);
    expect(screen.getByText('Oct 8, 2027')).toBeInTheDocument();
  });
});

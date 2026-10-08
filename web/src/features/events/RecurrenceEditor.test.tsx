import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { chooseOption, typeDate } from '../../test/fields';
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

const last = (fn: ReturnType<typeof vi.fn>) => fn.mock.lastCall?.[0] as RecurrenceValues;

describe('RecurrenceEditor', () => {
  it('edits a weekly rule with an end and exceptions', async () => {
    const user = userEvent.setup();
    const onValue = vi.fn();
    renderWithI18n(<Harness onValue={onValue} />);
    expect(screen.getByRole('status')).toHaveTextContent('Ne se répète pas');
    expect(screen.queryByText('Exceptions')).not.toBeInTheDocument();
    await chooseOption(user, 'Répétition', 'Toutes les semaines');
    const interval = screen.getByRole('spinbutton', { name: 'Toutes les … semaines' });
    await user.clear(interval);
    await user.type(interval, '2');
    await user.click(screen.getByRole('checkbox', { name: 'mardi' }));
    await user.click(screen.getByRole('checkbox', { name: 'jeudi' }));
    await user.click(screen.getByRole('checkbox', { name: 'jeudi' }));
    await chooseOption(user, 'Fin de la répétition', "Après un nombre d'occurrences");
    await user.type(screen.getByRole('spinbutton', { name: "Nombre d'occurrences" }), '4');
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Toutes les 2 semaines le mardi, 4 fois');
    await chooseOption(user, 'Fin de la répétition', 'À une date');
    await typeDate(user, "Jusqu'au (inclus)", '2026-12-31');

    expect(screen.getByText('Aucune exception.')).toBeInTheDocument();
    for (const day of ['2026-10-20', '2026-10-20', '2026-10-13']) {
      await typeDate(user, 'Date à exclure', day);
      await user.click(screen.getByRole('button', { name: 'Exclure' }));
    }
    expect(last(onValue)).toMatchObject({
      freq: 'weekly',
      interval: '2',
      byDay: ['TU'],
      end: 'until',
      until: '2026-12-31',
      exdates: ['2026-10-13T18:00:00+02:00', '2026-10-20T18:00:00+02:00'],
    });
    await user.click(
      screen.getAllByRole('button', { name: /Retirer l'exception/ })[0] as HTMLElement,
    );
    expect(last(onValue).exdates).toEqual(['2026-10-20T18:00:00+02:00']);
  });

  it('edits a custom rule and all-day exceptions', async () => {
    const user = userEvent.setup();
    const onValue = vi.fn();
    renderWithI18n(<Harness onValue={onValue} allDay start="2026-10-08" />, 'en');
    await chooseOption(user, 'Repeat', 'Custom rule');
    await user.type(screen.getByRole('textbox', { name: /^RRULE/ }), 'FREQ=YEARLY');
    expect(screen.getByRole('status')).toHaveTextContent('Custom rule: FREQ=YEARLY');
    await typeDate(user, 'Date to exclude', '2027-10-08');
    await user.click(screen.getByRole('button', { name: 'Exclude' }));
    expect(last(onValue).exdates).toEqual(['2027-10-08T00:00:00+02:00']);
    expect(screen.getByText('Oct 8, 2027')).toBeInTheDocument();
  });
});

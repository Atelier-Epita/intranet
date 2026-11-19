import { Calendar, ChevronDown } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { DemoAgenda } from './DemoAgenda';
import type { Concept } from './shared';

export function CalendarDisclosure({ concept }: { concept: Concept }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  return (
    <details
      className="design-calendar-disclosure design-wrap"
      onToggle={(event) => setOpen(event.currentTarget.open)}
    >
      <summary>
        <Calendar aria-hidden="true" />
        <span>{t('designs.play.fullCalendar')}</span>
        <ChevronDown aria-hidden="true" />
      </summary>
      {open && <DemoAgenda concept={concept} />}
    </details>
  );
}

import { Button } from '@ui/base/buttons/button';
import { ArrowLeft } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { usePhone } from '../../lib/usePhone';
import { DueChips } from './DueChips';
import { Stepper } from './Stepper';

/** Steps of a loan: the sheet is saved after `due`, then completed with `photos` and `sign`. */
export const FLOW_STEPS = ['borrower', 'items', 'due', 'photos', 'sign'] as const;
export type FlowStep = (typeof FLOW_STEPS)[number];

interface FlowStepperProps {
  current: FlowStep;
  /** Steps that can be opened from the progress bar. */
  reachable: (step: FlowStep) => boolean;
  onSelect: (step: FlowStep) => void;
  focusOnMount?: boolean;
}

/** Progress of a loan, the same from the borrower to the signature. */
export function FlowStepper(props: FlowStepperProps) {
  const { t } = useTranslation();
  return (
    <Stepper
      steps={FLOW_STEPS}
      label={t('borrowing.create.steps')}
      labelOf={(s) => t(`borrowing.create.step.${s}`)}
      {...props}
    />
  );
}

interface DueFieldsProps {
  due: string;
  purpose: string;
  invalid: boolean;
  onDue: (due: string) => void;
  onPurpose: (purpose: string) => void;
}

/** Return date (quick choices or exact) and purpose of a loan. */
export function DueFields({ due, purpose, invalid, onDue, onPurpose }: DueFieldsProps) {
  const { t } = useTranslation();
  return (
    <>
      <DueChips value={due} onChange={onDue} />
      <TextInput
        label={t('borrowing.fields.due')}
        type="datetime-local"
        isRequired
        value={due}
        error={invalid ? 'future' : undefined}
        hint={t('borrowing.create.dueHint')}
        onChange={onDue}
      />
      <TextAreaField
        label={t('borrowing.fields.purpose')}
        maxLength={500}
        rows={3}
        value={purpose}
        onChange={onPurpose}
      />
    </>
  );
}

/** Previous step; only the arrow on phones, to leave the line to the main button. */
export function BackButton({ onPress }: { onPress: () => void }) {
  const { t } = useTranslation();
  const phone = usePhone();
  const label = t('borrowing.create.back');
  return (
    <Button
      color="secondary"
      size="lg"
      iconLeading={ArrowLeft}
      aria-label={phone ? label : undefined}
      className="max-sm:min-w-14"
      onPress={onPress}
    >
      {phone ? undefined : label}
    </Button>
  );
}

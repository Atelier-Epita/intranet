import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useStepUpRetry } from '../../app/stepUp';
import { TextAreaField } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { SensitiveNotice } from './ui';

export interface DecisionModalProps {
  title: string;
  /** Runs the approval (`approve`) or refusal (`refuse`) with the optional comment. */
  decide: (action: 'approve' | 'refuse', comment?: string) => Promise<unknown>;
  onClose: () => void;
}

/**
 * Approval / refusal of a purchase request or an expense claim, with a comment (sensitive: asks
 * for a second factor when the session needs a step-up).
 */
export function DecisionModal({ title, decide, onClose }: DecisionModalProps) {
  const { t } = useTranslation();
  const retry = useStepUpRetry();
  const [comment, setComment] = useState('');
  const move = useMutation({
    mutationFn: (action: 'approve' | 'refuse') =>
      retry(() => decide(action, comment.trim() || undefined)),
    onSuccess: (_, action) => {
      toast.success(t(action === 'approve' ? 'finance.approved' : 'finance.refused'));
      onClose();
    },
  });
  return (
    <AppModal
      isOpen
      onOpenChange={(o) => !o && !move.isPending && onClose()}
      title={title}
      size="md"
      footer={
        <>
          <Button
            color="secondary-destructive"
            size="md"
            isDisabled={move.isPending}
            onPress={() => move.mutate('refuse')}
          >
            {t('finance.purchases.refuse')}
          </Button>
          <Button size="md" isLoading={move.isPending} onPress={() => move.mutate('approve')}>
            {t('finance.purchases.approve')}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <SensitiveNotice />
        <TextAreaField
          label={t('finance.comment')}
          rows={3}
          maxLength={1000}
          value={comment}
          onChange={setComment}
        />
        {move.isError && <ProblemAlert error={move.error} />}
      </div>
    </AppModal>
  );
}

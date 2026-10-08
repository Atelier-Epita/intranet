import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { requestPurchase } from '../../api/financeOps';
import { serverFieldErrors } from '../../lib/forms';
import { PurchaseForm, purchaseValues } from './PurchaseForm';
import { financeKeys } from './queries';

/** New purchase request. */
export function PurchaseFormPage() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [initial] = useState(() => purchaseValues(undefined, i18n.language));
  const save = useMutation({
    mutationFn: requestPurchase,
    onSuccess: async (p) => {
      await client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
      await navigate({ to: '/app/finance/purchases/$purchaseId', params: { purchaseId: p.id } });
    },
  });
  return (
    <section aria-labelledby="purchase-new-title">
      <p>
        <Link to="/app/finance/purchases">{t('finance.backToList')}</Link>
      </p>
      <h2 id="purchase-new-title">{t('finance.purchases.new')}</h2>
      <PurchaseForm
        initial={initial}
        serverErrors={serverFieldErrors(save.error)}
        pending={save.isPending}
        error={save.error}
        onSubmit={(input) => save.mutate(input)}
      />
    </section>
  );
}

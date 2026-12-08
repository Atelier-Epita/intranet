import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteArticle } from '../../api/orders';
import type { Article, OrderSummary } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { ArticleForm } from './ArticleForm';
import { Intake } from './Intake';
import { duration, orderKeys } from './shared';

/** Articles and their markings, then how the client sends the list. */
export function SetupTab({ id, order }: { id: string; order: OrderSummary }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [editing, setEditing] = useState<Article | 'new' | null>(null);
  const remove = useMutation({
    mutationFn: (articleId: string) => deleteArticle(id, articleId),
    onSettled: () => client.invalidateQueries({ queryKey: orderKeys.all }),
  });
  return (
    <div className="flex flex-col gap-6">
      <section className="flex flex-col gap-3">
        <h3 className="font-semibold text-md text-primary">{t('orders.setup.articles')}</h3>
        {!order.articles.length && (
          <p className="text-sm text-tertiary">{t('orders.setup.none')}</p>
        )}
        {remove.isError && <ProblemAlert error={remove.error} />}
        {order.articles.map((a) => (
          <div key={a.id} className="rounded-xl p-4 ring-1 ring-secondary ring-inset">
            <p className="font-semibold text-md text-primary">
              {[a.label, a.color].filter(Boolean).join(' ')}
            </p>
            <p className="text-sm text-tertiary">{a.sizes.join(' ')}</p>
            <ul className="my-2 text-secondary text-sm">
              {a.operations.map((o) => (
                <li key={o.id}>
                  {o.label}: {t(`orders.techniques.${o.technique}`)}, {t(`orders.zones.${o.zone}`)},{' '}
                  {duration(o.minutes, t)}
                </li>
              ))}
            </ul>
            <div className="flex gap-3">
              <Button size="sm" color="secondary" onPress={() => setEditing(a)}>
                {t('common.edit')}
              </Button>
              <Button
                size="sm"
                color="link-destructive"
                onPress={async () => {
                  const ok = await confirm({
                    title: t('orders.setup.removeTitle', { name: a.label }),
                    destructive: true,
                  });
                  if (ok) remove.mutate(a.id);
                }}
              >
                {t('orders.setup.remove')}
              </Button>
            </div>
          </div>
        ))}
        <Button
          className="self-start"
          color="secondary"
          iconLeading={Plus}
          onPress={() => setEditing('new')}
        >
          {t('orders.setup.add')}
        </Button>
      </section>
      {order.articles.length > 0 && <Intake id={id} />}
      {editing && (
        <ArticleForm
          id={id}
          article={editing === 'new' ? undefined : editing}
          onClose={() => setEditing(null)}
        />
      )}
    </div>
  );
}

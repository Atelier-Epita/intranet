import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { changeOrderStatus, createOrderQuote, deleteOrder } from '../../api/sales';
import type { Order, OrderStatus } from '../../api/salesTypes';
import { ActionBar } from '../../components/ActionBar';
import type { FieldErrors } from '../../components/form/errors';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { toast } from '../../components/toast';
import { salesKeys } from './access';
import { MutationErrors } from './MutationErrors';

export interface OrderActionsProps {
  order: Order;
  /** Something required is missing: the order cannot be confirmed yet. */
  isIncomplete: boolean;
  onEdit: () => void;
  onInvoice: () => void;
  onProject: () => void;
  onPurchases?: () => void;
  onChanged: (order: Order) => void;
  /** Fields the server wants before confirming. */
  onRefused: (fields: FieldErrors) => void;
  onDeleted: () => void;
}

interface Action {
  key: string;
  label: string;
  onPress: () => void;
  color?: 'secondary' | 'secondary-destructive';
  icon?: typeof Edit01;
  isLoading?: boolean;
  isDisabled?: boolean;
}

/** Workflow actions of an order; the server says which ones are possible. */
export function OrderActions(props: OrderActionsProps): ReactNode {
  const { order, isIncomplete, onChanged, onRefused } = props;
  const { t } = useTranslation();
  const dialog = useActionDialog();
  const can = order.capabilities;
  const move = useMutation({
    mutationFn: (status: OrderStatus) => changeOrderStatus(order.id, status),
    onSuccess: (o) => {
      onChanged(o);
      toast.success(t('sales.orders.statusChanged'));
    },
  });
  const quote = useMutation({
    mutationFn: () => createOrderQuote(order.id),
    onSuccess: (o) => {
      onChanged(o);
      toast.success(t('sales.orders.quoteCreated'));
    },
  });

  const confirm = (status: 'confirmed' | 'cancelled', destructive = false) =>
    dialog.ask({
      title: t(`sales.orders.confirmMove.${status}`, { number: order.number }),
      description: t(`sales.orders.confirmMoveHint.${status}`, { defaultValue: '' }) || undefined,
      confirmLabel: t(`sales.orders.moveTo.${status}`),
      destructive,
      success: t('sales.orders.statusChanged'),
      run: async () => {
        try {
          onChanged(await changeOrderStatus(order.id, status));
        } catch (err) {
          if (err instanceof ApiError && err.problem.fields) onRefused(err.problem.fields);
          throw err;
        }
      },
    });

  const next = order.next_status;
  const actions: (Action | false | undefined)[] = [
    can.edit && {
      key: 'edit',
      label: t('common.edit'),
      icon: Edit01,
      color: 'secondary',
      onPress: props.onEdit,
    },
    can.confirm && {
      key: 'confirm',
      label: t('sales.orders.moveTo.confirmed'),
      isDisabled: isIncomplete,
      onPress: () => confirm('confirmed'),
    },
    can.advance &&
      next && {
        key: 'advance',
        label: t(`sales.orders.moveTo.${next}`),
        isLoading: move.isPending,
        onPress: () => move.mutate(next),
      },
    can.project && {
      key: 'project',
      label: t('sales.project.create'),
      onPress: props.onProject,
    },
    can.quote && {
      key: 'quote',
      label: t('sales.orders.generateQuote'),
      color: 'secondary',
      isLoading: quote.isPending,
      onPress: () => quote.mutate(),
    },
    can.invoice && {
      key: 'invoice',
      label: t('sales.orders.generateInvoice'),
      color: 'secondary',
      onPress: props.onInvoice,
    },
    props.onPurchases && {
      key: 'purchases',
      label: t('sales.purchases.open'),
      color: 'secondary',
      onPress: props.onPurchases,
    },
    can.cancel && {
      key: 'cancel',
      label: t('sales.orders.moveTo.cancelled'),
      color: 'secondary-destructive',
      onPress: () => confirm('cancelled', true),
    },
    can.delete && {
      key: 'delete',
      label: t('common.delete'),
      icon: Trash01,
      color: 'secondary-destructive',
      onPress: () =>
        dialog.askDelete({
          title: t('sales.orders.deleteConfirm', { number: order.number }),
          success: t('sales.deleted'),
          run: () => deleteOrder(order.id),
          invalidate: salesKeys.orders(),
          onDone: props.onDeleted,
        }),
    },
  ];

  return (
    <>
      <ActionBar>
        {actions.map(
          (a) =>
            a && (
              <Button
                key={a.key}
                size="sm"
                color={a.color ?? 'primary'}
                iconLeading={a.icon}
                isLoading={a.isLoading}
                isDisabled={a.isDisabled}
                showTextWhileLoading
                onPress={a.onPress}
              >
                {a.label}
              </Button>
            ),
        )}
      </ActionBar>
      <MutationErrors of={[move, quote]} />
      {dialog.element}
    </>
  );
}

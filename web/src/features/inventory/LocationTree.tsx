import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteLocation, moveLocation } from '../../api/inventoryOps';
import type { Location } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Permissions } from '../../lib/permissions';
import { LocationForm } from './LocationForm';
import { LocationSelect } from './LocationSelect';
import styles from './LocationTree.module.css';
import { inventoryKeys, useLocationChildren, useLocationTypes } from './queries';

/** Lazily expanded location tree of a site. */
export function LocationTree({ site }: { site: string }) {
  const { t } = useTranslation();
  const roots = useLocationChildren(site, 'root');
  return (
    <QueryState query={roots}>
      {(nodes) =>
        nodes.length === 0 ? (
          <p className="muted">{t('inventory.locations.empty')}</p>
        ) : (
          <ul className={styles.tree}>
            {nodes.map((n) => (
              <Node key={n.id} node={n} />
            ))}
          </ul>
        )
      }
    </QueryState>
  );
}

type Mode = 'none' | 'add' | 'edit' | 'move';

function Node({ node }: { node: Location }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const types = useLocationTypes(node.site_id);
  const [open, setOpen] = useState(false);
  const [mode, setMode] = useState<Mode>('none');
  const [target, setTarget] = useState('');
  const children = useLocationChildren(open ? node.site_id : undefined, node.id);
  const refresh = () => client.invalidateQueries({ queryKey: inventoryKeys.locations() });
  const remove = useMutation({ mutationFn: () => deleteLocation(node.id), onSuccess: refresh });
  const move = useMutation({
    mutationFn: () => moveLocation(node.id, target),
    onSuccess: () => {
      setMode('none');
      return refresh();
    },
  });
  const typeName = types.data?.find((ty) => ty.key === node.type)?.name ?? node.type;
  const toggleMode = (m: Mode) => setMode(mode === m ? 'none' : m);

  return (
    <li>
      <div className={styles.row}>
        <button
          type="button"
          className="button button-small"
          aria-expanded={open}
          aria-label={t(open ? 'inventory.locations.collapse' : 'inventory.locations.expand', {
            name: node.name,
          })}
          onClick={() => setOpen((o) => !o)}
        >
          <span aria-hidden="true">{open ? '−' : '+'}</span>
        </button>
        <strong>{node.name}</strong> <span className="badge">{typeName}</span>
        <Link to="/app/inventaire" search={{ site: node.site_id, location: node.id }}>
          {t('inventory.locations.items')}
        </Link>
        <span className="actions">
          {can(Permissions.locationCreate) && (
            <button type="button" className="button button-small" onClick={() => toggleMode('add')}>
              {t('inventory.locations.addChild')}
            </button>
          )}
          {can(Permissions.locationUpdate) && (
            <>
              <button
                type="button"
                className="button button-small"
                onClick={() => toggleMode('edit')}
              >
                {t('common.edit')}
              </button>
              <button
                type="button"
                className="button button-small"
                onClick={() => toggleMode('move')}
              >
                {t('inventory.locations.move')}
              </button>
            </>
          )}
          {can(Permissions.locationDelete) && (
            <ConfirmAction
              danger
              label={t('common.delete')}
              message={t('inventory.locations.deleteConfirm', { name: node.name })}
              onConfirm={() => remove.mutateAsync()}
            />
          )}
        </span>
      </div>
      {mode === 'add' && (
        <LocationForm site={node.site_id} parent={node.id} onDone={() => setOpen(true)} />
      )}
      {mode === 'edit' && (
        <LocationForm
          site={node.site_id}
          parent={node.parent_id ?? ''}
          location={node}
          onDone={() => setMode('none')}
        />
      )}
      {mode === 'move' && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            move.mutate();
          }}
        >
          <LocationSelect
            site={node.site_id}
            value=""
            exclude={node.id}
            label={t('inventory.locations.newParent')}
            onChange={setTarget}
          />
          <button type="submit" className="button" disabled={move.isPending}>
            {t('inventory.locations.moveApply')}
          </button>
        </form>
      )}
      {(remove.error || move.error) && <ProblemAlert error={remove.error ?? move.error} />}
      {open && (
        <QueryState query={children}>
          {(nodes) =>
            nodes.length === 0 ? (
              <p className="muted hint">{t('inventory.locations.noChildren')}</p>
            ) : (
              <ul className={styles.tree}>
                {nodes.map((n) => (
                  <Node key={n.id} node={n} />
                ))}
              </ul>
            )
          }
        </QueryState>
      )}
    </li>
  );
}

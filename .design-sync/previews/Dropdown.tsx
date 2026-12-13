import { Button, Dropdown } from '@atelier/web';
import { Edit01, Copy01, Trash01, Download01 } from '@untitledui/icons';

const wrap = { minHeight: 260, paddingTop: 4 } as const;

export const Default = () => (
  <div style={wrap}>
    <Dropdown.Root defaultOpen>
      <Button color="secondary" size="md">Actions</Button>
      <Dropdown.Popover>
        <Dropdown.Menu>
          <Dropdown.Item icon={Edit01} label="Modifier" addon="⌘E" />
          <Dropdown.Item icon={Copy01} label="Dupliquer" />
          <Dropdown.Item icon={Download01} label="Exporter en CSV" />
          <Dropdown.Separator />
          <Dropdown.Item icon={Trash01} label="Supprimer" />
        </Dropdown.Menu>
      </Dropdown.Popover>
    </Dropdown.Root>
  </div>
);

export const Sections = () => (
  <div style={wrap}>
    <Dropdown.Root defaultOpen>
      <Button color="secondary" size="md">Affichage</Button>
      <Dropdown.Popover>
        <Dropdown.Menu selectionMode="single" defaultSelectedKeys={['liste']}>
          <Dropdown.Section>
            <Dropdown.SectionHeader className="px-4 py-1 text-xs text-tertiary">Vue</Dropdown.SectionHeader>
            <Dropdown.Item id="liste" label="Liste" />
            <Dropdown.Item id="grille" label="Grille" />
            <Dropdown.Item id="calendrier" label="Calendrier" />
          </Dropdown.Section>
        </Dropdown.Menu>
      </Dropdown.Popover>
    </Dropdown.Root>
  </div>
);

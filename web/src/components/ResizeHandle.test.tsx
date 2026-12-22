import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { useStoredWidth } from '../lib/useStoredWidth';
import { ResizeHandle } from './ResizeHandle';

function Box({ centred, unfoldAt }: { centred?: boolean; unfoldAt?: number }) {
  const [width, setWidth] = useStoredWidth('box');
  return (
    <ResizeHandle
      label="Resize"
      value={width ?? 20}
      min={10}
      max={30}
      onResize={setWidth}
      centred={centred}
      unfoldAt={unfoldAt}
    />
  );
}

const handle = () => screen.getByRole('separator', { name: 'Resize' });
const stored = () => localStorage.getItem('atelier.width.box');

function drag(from: number, to: number) {
  fireEvent.pointerDown(handle(), { button: 0, clientX: from });
  fireEvent.pointerMove(handle(), { clientX: to });
  fireEvent.pointerUp(handle());
}

describe('ResizeHandle', () => {
  it('follows the pointer within its bounds and only while pressed', () => {
    render(<Box />);
    fireEvent.pointerMove(handle(), { clientX: 500 });
    expect(stored()).toBeNull();
    drag(0, 32);
    expect(handle()).toHaveAttribute('aria-valuenow', '22');
    expect(stored()).toBe('22');
    drag(0, 5000);
    expect(stored()).toBe('30');
    drag(0, -5000);
    expect(stored()).toBe('10');
    fireEvent.pointerDown(handle(), { button: 2, clientX: 0 });
    fireEvent.pointerMove(handle(), { clientX: 64 });
    expect(stored()).toBe('10');
  });

  it('grows a centred element on both sides', () => {
    render(<Box centred />);
    drag(0, 32);
    expect(stored()).toBe('24');
  });

  it('is driven by the keyboard and goes back to the default width', async () => {
    const user = userEvent.setup();
    render(<Box />);
    handle().focus();
    await user.keyboard('{ArrowRight}');
    expect(stored()).toBe('21');
    await user.keyboard('{ArrowLeft}{ArrowLeft}');
    expect(stored()).toBe('19');
    await user.keyboard('{End}');
    expect(stored()).toBe('30');
    await user.keyboard('{Home}a');
    expect(stored()).toBe('10');
    await user.keyboard('{Enter}');
    expect(stored()).toBeNull();
    drag(0, 32);
    await user.dblClick(handle());
    expect(stored()).toBeNull();
  });

  it('unfolds in one step', async () => {
    render(<Box unfoldAt={25} />);
    handle().focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(stored()).toBe('25');
  });
});

describe('useStoredWidth', () => {
  it('restores the last width and ignores a broken one', () => {
    localStorage.setItem('atelier.width.box', '25');
    const { unmount } = render(<Box />);
    expect(handle()).toHaveAttribute('aria-valuenow', '25');
    unmount();
    localStorage.setItem('atelier.width.box', 'wide');
    render(<Box />);
    expect(handle()).toHaveAttribute('aria-valuenow', '20');
  });

  it('still resizes when the storage is blocked', () => {
    const blocked = () => {
      throw new Error('blocked');
    };
    vi.stubGlobal('localStorage', { getItem: blocked, setItem: blocked, removeItem: blocked });
    render(<Box />);
    drag(0, 32);
    expect(handle()).toHaveAttribute('aria-valuenow', '22');
  });
});

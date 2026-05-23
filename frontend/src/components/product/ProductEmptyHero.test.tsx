import { fireEvent, render, screen } from '@testing-library/react';
import { ProductEmptyHero } from './ProductEmptyHero';

describe('ProductEmptyHero', () => {
  it('fires primary action', () => {
    const onPrimary = vi.fn();
    render(
      <ProductEmptyHero
        title="T"
        description="D"
        primaryLabel="Go"
        onPrimary={onPrimary}
      />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'Go' }));
    expect(onPrimary).toHaveBeenCalledTimes(1);
  });
});

import { render, screen } from '@testing-library/react';
import { I18nextProvider } from 'react-i18next';
import { createInstance } from 'i18next';
import { initReactI18next } from 'react-i18next';
import { ProductComplianceBanner } from './ProductComplianceBanner';
import en from '@/i18n/resources/en/index';

const testI18n = createInstance();

beforeAll(async () => {
  await testI18n.use(initReactI18next).init({
    lng: 'en',
    resources: { en: { translation: en as unknown as Record<string, unknown> } },
    interpolation: { escapeValue: false },
  });
});

describe('ProductComplianceBanner', () => {
  it('renders localized risk notice', () => {
    render(
      <I18nextProvider i18n={testI18n}>
        <ProductComplianceBanner />
      </I18nextProvider>,
    );
    expect(screen.getByText('Risk notice')).toBeInTheDocument();
  });
});

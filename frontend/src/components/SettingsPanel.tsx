import type { ChangeEvent } from 'react';
import { MAX_DECIMAL_PLACES, ROUNDING_OPTIONS, isRounding, type Settings } from '../logic/settings';

interface SettingsPanelProps {
  id: string;
  settings: Settings;
  onChange: (settings: Settings) => void;
}

const AUTO = 'auto';
const PLACES = Array.from({ length: MAX_DECIMAL_PLACES + 1 }, (_, i) => i);

export function SettingsPanel({ id, settings, onChange }: SettingsPanelProps) {
  const changeRounding = (event: ChangeEvent<HTMLInputElement>) => {
    if (isRounding(event.target.value)) {
      onChange({ ...settings, rounding: event.target.value });
    }
  };
  const changePlaces = (event: ChangeEvent<HTMLSelectElement>) => {
    const value = event.target.value;
    onChange({ ...settings, decimalPlaces: value === AUTO ? null : Number(value) });
  };

  return (
    <section id={id} className="settings" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`} className="settings__title">
        Settings
      </h2>
      <fieldset className="settings__group">
        <legend>Rounding</legend>
        {ROUNDING_OPTIONS.map((option) => (
          <label key={option.value} className="settings__option">
            <input
              type="radio"
              name={`${id}-rounding`}
              value={option.value}
              checked={settings.rounding === option.value}
              onChange={changeRounding}
              aria-describedby={`${id}-${option.value}-example`}
            />
            <span className="settings__option-text">
              <span>{option.label}</span>
              <span id={`${id}-${option.value}-example`} className="settings__hint">
                {option.example}
              </span>
            </span>
          </label>
        ))}
      </fieldset>
      <div className="settings__group">
        <label htmlFor={`${id}-places`}>Decimal places</label>
        <select
          id={`${id}-places`}
          value={settings.decimalPlaces === null ? AUTO : String(settings.decimalPlaces)}
          onChange={changePlaces}
        >
          <option value={AUTO}>Auto (up to 34 significant digits)</option>
          {PLACES.map((places) => (
            <option key={places} value={places}>
              {places}
            </option>
          ))}
        </select>
      </div>
    </section>
  );
}

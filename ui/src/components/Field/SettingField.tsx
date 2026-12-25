import type { GameSetting } from '../../lib/serverForm'
import { CheckField } from './CheckField'
import { Field } from './Field'
import { SelectField } from './SelectField'

type SettingFieldProps = {
  setting: GameSetting
  value: string
  onChange: (value: string) => void
}

/** Help text that's a web address becomes a link (the EULA, for example). */
function helpText(help: string) {
  if (!help.startsWith('https://')) return help || undefined
  return (
    <a href={help} target="_blank" rel="noreferrer">
      Read it here
    </a>
  )
}

/**
 * Draws the right input for one game setting, picked by its type. This is
 * how the form gets built from the template instead of being hand-written.
 */
export function SettingField({ setting, value, onChange }: SettingFieldProps) {
  const label = setting.required && !setting.accept ? `${setting.label} *` : setting.label

  switch (setting.type) {
    case 'BOOL':
      return (
        <CheckField
          label={label}
          hint={helpText(setting.help)}
          checked={value === 'true'}
          onChange={(e) => onChange(String(e.target.checked))}
        />
      )
    case 'ENUM':
      return (
        <SelectField
          label={label}
          hint={setting.help || undefined}
          options={setting.options}
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      )
    case 'INT':
      return (
        <Field
          label={label}
          hint={setting.help || undefined}
          type="number"
          inputMode="numeric"
          min={setting.min ?? undefined}
          max={setting.max ?? undefined}
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      )
    default:
      return (
        <Field
          label={label}
          hint={setting.help || undefined}
          type={setting.secret ? 'password' : 'text'}
          autoComplete={setting.secret ? 'new-password' : 'off'}
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      )
  }
}

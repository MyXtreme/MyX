import { useNumberField, type NumberFieldOptions } from "./useNumberField";
import styles from "./number-field.module.css";

export interface NumberFieldProps extends NumberFieldOptions {
  /** What is entered ("Custom time"); the accessible name. */
  label: string;
  /** Stands after the number ("seconds"), when there is one. */
  unit?: string;
  /** Shown while there is no number. */
  placeholder?: string;
}

/** A whole number within limits, or none when it is left empty. */
export function NumberField({
  label,
  unit,
  placeholder,
  ...options
}: NumberFieldProps) {
  const inputProps = useNumberField(options);
  return (
    // A click on the unit belongs to the field too.
    <label className={styles.field}>
      <input
        {...inputProps}
        type="text"
        inputMode="numeric"
        autoComplete="off"
        className={styles.input}
        size={String(options.max).length}
        aria-label={label}
        placeholder={placeholder}
      />
      {unit && inputProps.value !== "" && (
        <span className={styles.unit}>{unit}</span>
      )}
    </label>
  );
}

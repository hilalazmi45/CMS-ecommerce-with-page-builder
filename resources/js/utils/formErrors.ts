/** Messages for a field and its array rows, e.g. "regions" and "regions.0". */
export function errorsFor(errors: Partial<Record<string, string>>, field: string): string[] {
    return Object.entries(errors).flatMap(([key, message]) =>
        message && (key === field || key.startsWith(`${field}.`)) ? [message] : [],
    );
}

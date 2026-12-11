// What holds back a reload the dashboard makes by itself (S-0942): anything on the page a reload
// would lose. Most forms keep no draft of what is typed into them, so rather than each saying so,
// what the user types into any field counts while the field is on the page and holds something other
// than it did before. A page holds it back for anything else with holdReload.

const holds = new Set<() => boolean>();

/** Holds reloads back while held answers true, until the returned function is called. */
export function holdReload(held: () => boolean): () => void {
	holds.add(held);
	return () => void holds.delete(held);
}

type Control = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;

/** Each field the user changed, with what it held before. */
const changed = new Map<Control, string>();
/** What a field the user has been in held when they last entered it. */
let entered = new WeakMap<Control, string>();

/** The field an event is from, when what is in it would be lost: a field for text, except a
 * search, and inside a form a choice too. Outside one a choice is a filter, which asks for nothing
 * to be saved. */
function fieldOf(target: EventTarget | null): Control | null {
	if (target instanceof HTMLTextAreaElement) return target;
	if (target instanceof HTMLSelectElement) return target.form ? target : null;
	if (!(target instanceof HTMLInputElement) || target.type === 'search') return null;
	return target.form || !isToggle(target) ? target : null;
}

function isToggle(c: Control): boolean {
	return c.type === 'checkbox' || c.type === 'radio';
}

function valueOf(c: Control): string {
	return isToggle(c) ? String((c as HTMLInputElement).checked) : c.value;
}

function onFocus(e: Event) {
	const c = fieldOf(e.target);
	if (c && !changed.has(c)) entered.set(c, valueOf(c));
}

function onInput(e: Event) {
	const c = fieldOf(e.target);
	if (!c || changed.has(c)) return;
	// a field changed without being entered: a toggle was the other way, a field for text empty
	const before = entered.get(c) ?? (isToggle(c) ? String(!(c as HTMLInputElement).checked) : '');
	changed.set(c, before);
}

/** Follows what the user types on the page until the returned function is called. */
export function trackInput(): () => void {
	const field = fieldOf(document.activeElement);
	if (field) entered.set(field, valueOf(field));
	document.addEventListener('focusin', onFocus, true);
	document.addEventListener('input', onInput, true);
	return () => {
		document.removeEventListener('focusin', onFocus, true);
		document.removeEventListener('input', onInput, true);
		changed.clear();
		entered = new WeakMap();
	};
}

/** Whether a field on the page holds something the user changed it to. */
function unsavedInput(): boolean {
	for (const [c, before] of changed) if (!c.isConnected || valueOf(c) === before) changed.delete(c);
	return changed.size > 0;
}

/** Whether a reload now would lose something. */
export function reloadHeld(): boolean {
	return unsavedInput() || [...holds].some((held) => held());
}

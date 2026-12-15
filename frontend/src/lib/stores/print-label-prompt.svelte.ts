// The one question a print started from a control with no form of its own
// asks: what the print is for and whose filament it uses. One store for the
// app, so the dialog is drawn once and any screen can ask.
import type { PrintLabel } from '@prusa/connect-ui/domain';

type Answer = (label: PrintLabel | undefined) => void;

export class PrintLabelPrompt {
  #answer = $state.raw<Answer | undefined>(undefined);

  /** True while a question waits for the person. */
  get open(): boolean {
    return this.#answer !== undefined;
  }

  /**
   * Asks, and answers both choices or undefined when the person cancels. A
   * second question replaces the first, which is answered undefined.
   */
  ask(): Promise<PrintLabel | undefined> {
    this.#answer?.(undefined);

    return new Promise((resolve) => {
      this.#answer = resolve;
    });
  }

  /** The person's answer to the question waiting. */
  answer(label: PrintLabel | undefined): void {
    const waiting = this.#answer;
    this.#answer = undefined;
    waiting?.(label);
  }
}

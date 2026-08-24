import { TestBed } from '@angular/core/testing';
import { componentTestProviders } from '../../../testing/test-providers';
import { AssetRegNumberInputComponent } from './asset-reg-number-input.component';

// Render + logic spec for the ported AssetRegNumberInputComponent. The reg
// number is now persisted via the parent's full-asset save (the live
// assetus backend has no standalone reg-number update); submit() propagates the
// value upward and marks the control pristine.
describe('AssetRegNumberInputComponent', () => {
  let fixture: ReturnType<
    typeof TestBed.createComponent<AssetRegNumberInputComponent>
  >;
  let component: AssetRegNumberInputComponent;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [AssetRegNumberInputComponent],
      providers: [...componentTestProviders()],
    });
    fixture = TestBed.createComponent(AssetRegNumberInputComponent);
    component = fixture.componentInstance;
    fixture.componentRef.setInput('space', undefined);
    fixture.componentRef.setInput('assetID', undefined);
    fixture.componentRef.setInput('countyID', undefined);
    fixture.componentRef.setInput('regNumber', undefined);
  });

  it('creates and renders', () => {
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  it('syncs the form control from the regNumber input on change', () => {
    fixture.componentRef.setInput('regNumber', 'ABC123');
    component.ngOnChanges({ regNumber: {} as never });
    expect(
      (component as unknown as { regNumberControl: { value: string } })
        .regNumberControl.value,
    ).toBe('ABC123');
  });

  it('submit propagates the reg number upward and marks the control pristine', () => {
    const regNumberChange = vi.fn();
    component.regNumberChange.subscribe(regNumberChange);
    fixture.componentRef.setInput('space', { id: 's1' } as never);
    fixture.componentRef.setInput('assetID', 'a1');
    const control = (
      component as unknown as {
        regNumberControl: {
          setValue(v: string): void;
          markAsDirty(): void;
          dirty: boolean;
        };
      }
    ).regNumberControl;
    control.setValue('XYZ789');
    control.markAsDirty();

    (component as unknown as { submit(): void }).submit();

    expect(regNumberChange).toHaveBeenCalledWith('XYZ789');
    expect(control.dirty).toBe(false);
  });

  it('submit is a no-op without a space id', () => {
    const regNumberChange = vi.fn();
    component.regNumberChange.subscribe(regNumberChange);
    fixture.componentRef.setInput('space', undefined);
    fixture.componentRef.setInput('assetID', 'a1');
    (component as unknown as { submit(): void }).submit();
    expect(regNumberChange).not.toHaveBeenCalled();
  });

  it('showSave reflects an unsaved dirty change and the hideSaveButton flag', () => {
    const c = component as unknown as {
      regNumberControl: { setValue(v: string): void; markAsDirty(): void };
      readonly showSave: boolean;
    };
    fixture.componentRef.setInput('regNumber', 'OLD');
    expect(c.showSave).toBe(false); // pristine
    c.regNumberControl.setValue('NEW');
    c.regNumberControl.markAsDirty();
    expect(c.showSave).toBe(true);
    fixture.componentRef.setInput('hideSaveButton', true);
    expect(c.showSave).toBe(false);
  });

  it('validate records the validated value so isValidated becomes true', () => {
    const c = component as unknown as {
      regNumberControl: { setValue(v: string): void };
      validate(): void;
      readonly isValidated: boolean;
    };
    c.regNumberControl.setValue('XYZ789');
    expect(c.isValidated).toBe(false);
    c.validate();
    expect(c.isValidated).toBe(true);
    // Editing the value invalidates the previously validated reg number.
    c.regNumberControl.setValue('OTHER');
    expect(c.isValidated).toBe(false);
  });

  it('skipOrNext emits the trimmed reg number and the skip event', () => {
    const regNumberChange = vi.fn();
    const isSkippedChange = vi.fn();
    component.regNumberChange.subscribe(regNumberChange);
    component.isSkippedChange.subscribe(isSkippedChange);
    (
      component as unknown as {
        regNumberControl: { setValue(v: string): void };
      }
    ).regNumberControl.setValue('  ZZ9  ');

    (component as unknown as { skipOrNext(): void }).skipOrNext();

    expect(regNumberChange).toHaveBeenCalledWith('ZZ9');
    expect(isSkippedChange).toHaveBeenCalled();
  });

  it('skipOrNext emits only the skip event when the value is empty', () => {
    const regNumberChange = vi.fn();
    const isSkippedChange = vi.fn();
    component.regNumberChange.subscribe(regNumberChange);
    component.isSkippedChange.subscribe(isSkippedChange);

    (component as unknown as { skipOrNext(): void }).skipOrNext();

    expect(regNumberChange).not.toHaveBeenCalled();
    expect(isSkippedChange).toHaveBeenCalled();
  });

  it('focusToRegNumberInput delegates to the IonInput setFocus', async () => {
    const setFocus = vi.fn(() => Promise.resolve());
    (component as unknown as { regNumberInput: unknown }).regNumberInput = {
      setFocus,
    };
    (
      component as unknown as { focusToRegNumberInput(): void }
    ).focusToRegNumberInput();
    expect(setFocus).toHaveBeenCalled();
  });

  it('renders the Validate/Skip controls in the new-asset flow', () => {
    fixture.componentRef.setInput('assetID', undefined);
    fixture.componentRef.setInput('isSkipped', false);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.textContent).toContain('Validate');
    expect(host.textContent).toContain('Skip');
  });
});

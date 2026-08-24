import { TestBed } from '@angular/core/testing';
import { componentTestProviders } from '../../../testing/test-providers';
import { MakeModelCardComponent } from './make-model-card.component';

// Render + logic spec for the ported MakeModelCardComponent.
describe('MakeModelCardComponent', () => {
  let fixture: ReturnType<
    typeof TestBed.createComponent<MakeModelCardComponent>
  >;
  let component: MakeModelCardComponent;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [MakeModelCardComponent],
      providers: componentTestProviders(),
    });
    fixture = TestBed.createComponent(MakeModelCardComponent);
    component = fixture.componentInstance;
  });

  it('creates and renders with a non-empty list of makes', () => {
    fixture.detectChanges();
    expect(component).toBeTruthy();
    expect(component.makes.length).toBeGreaterThan(0);
  });

  const isKnownMake = (): boolean =>
    (component as unknown as { isKnownMake(): boolean }).isKnownMake();
  const isKnownModel = (): boolean =>
    (component as unknown as { isKnownModel(): boolean }).isKnownModel();
  const onMakeChanged = (make?: string): void =>
    (
      component as unknown as { onMakeChanged(make?: string): void }
    ).onMakeChanged(make);
  const onModelChanged = (model?: string): void =>
    (
      component as unknown as { onModelChanged(model?: string): void }
    ).onModelChanged(model);

  it('emits the make and clears the model on a known make change', () => {
    const make = component.makes[0].id;
    fixture.componentRef.setInput('make', 'previous');
    fixture.componentRef.setInput('model', 'A4');
    const makeEmitted: (string | undefined)[] = [];
    const modelEmitted: (string | undefined)[] = [];
    component.make.subscribe((m) => makeEmitted.push(m));
    component.model.subscribe((m) => modelEmitted.push(m));

    onMakeChanged(make);

    expect(makeEmitted).toEqual([make]);
    expect(component.model()).toBe('');
    expect(modelEmitted).toContain('');
    // A known make repopulates the models list from its catalogue entry.
    expect(component.models.length).toBeGreaterThan(0);
  });

  it('empties the models list when the make is unknown', () => {
    fixture.componentRef.setInput('make', 'previous');
    const makeEmitted: (string | undefined)[] = [];
    component.make.subscribe((m) => makeEmitted.push(m));

    onMakeChanged('NotARealCarMake');

    expect(component.models).toEqual([]);
    expect(makeEmitted).toEqual(['NotARealCarMake']);
  });

  it('onModelChanged emits the current model', () => {
    fixture.componentRef.setInput('model', 'previous');
    const modelEmitted: (string | undefined)[] = [];
    component.model.subscribe((m) => modelEmitted.push(m));

    onModelChanged('A6');

    expect(modelEmitted).toEqual(['A6']);
  });

  it('isKnownMake reflects whether the make is in the catalogue', () => {
    fixture.componentRef.setInput('make', undefined);
    expect(isKnownMake()).toBe(false);
    fixture.componentRef.setInput('make', 'NotARealCarMake');
    expect(isKnownMake()).toBe(false);
    fixture.componentRef.setInput('make', component.makes[0].id);
    expect(isKnownMake()).toBe(true);
  });

  it('isKnownModel matches by id or title case-insensitively', () => {
    fixture.componentRef.setInput('model', undefined);
    expect(isKnownModel()).toBe(false);
    component.models = [{ id: 'A4', title: 'A4' }];
    fixture.componentRef.setInput('model', 'a4');
    expect(isKnownModel()).toBe(true);
    fixture.componentRef.setInput('model', 'Z9');
    expect(isKnownModel()).toBe(false);
  });
});

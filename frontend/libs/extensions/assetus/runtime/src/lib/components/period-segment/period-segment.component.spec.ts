import { TestBed } from '@angular/core/testing';
import { Period } from '@sneat/dto';
import { PeriodSegmentComponent } from './period-segment.component';

// Smoke + logic spec for the ported PeriodSegmentComponent. The component has no
// injected dependencies, but model() still requires Angular's injection
// context during construction.
describe('PeriodSegmentComponent', () => {
  let fixture: ReturnType<
    typeof TestBed.createComponent<PeriodSegmentComponent>
  >;
  let component: PeriodSegmentComponent;

  beforeEach(() => {
    TestBed.configureTestingModule({ imports: [PeriodSegmentComponent] });
    fixture = TestBed.createComponent(PeriodSegmentComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('segmentChanged updates period and emits the change', () => {
    const newPeriod: Period = 'month';
    const changedSpy = vi.fn();
    component.changed.subscribe(changedSpy);

    component.segmentChanged({ detail: { value: newPeriod } } as CustomEvent);

    expect(component.period()).toBe(newPeriod);
    expect(changedSpy).toHaveBeenCalledWith(newPeriod);
  });
});

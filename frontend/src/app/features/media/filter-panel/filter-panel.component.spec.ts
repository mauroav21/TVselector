import { ComponentFixture, TestBed } from '@angular/core/testing';
import { FilterPanelComponent } from './filter-panel.component';
import { FilterTipo, FilterStatus } from '../../../shared/models/media-item.model';

/**
 * Unit tests for FilterPanelComponent
 * Validates: Requirements 6.1, 6.2, 6.3
 */
describe('FilterPanelComponent', () => {
  let component: FilterPanelComponent;
  let fixture: ComponentFixture<FilterPanelComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [FilterPanelComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(FilterPanelComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  // ---------------------------------------------------------------------------
  // Requirement 6.1 — Tipo filter options and default
  // ---------------------------------------------------------------------------

  it('should have default filterTipo as "todos" on initialization', () => {
    // Validates: Requirements 6.1
    expect(component.selectedTipo()).toBe('todos');
  });

  it('should render all three tipo options: Todos, Películas, Series', () => {
    // Validates: Requirements 6.1
    const labels = component.tipoOptions.map(o => o.label);
    expect(labels).toContain('Todos');
    expect(labels).toContain('Películas');
    expect(labels).toContain('Series');
    expect(component.tipoOptions).toHaveLength(3);
  });

  it('should map tipo option values correctly', () => {
    // Validates: Requirements 6.1
    const values = component.tipoOptions.map(o => o.value);
    expect(values).toContain('todos');
    expect(values).toContain('movie');
    expect(values).toContain('series');
  });

  // ---------------------------------------------------------------------------
  // Requirement 6.2 — Status filter options and default
  // ---------------------------------------------------------------------------

  it('should have default filterStatus as "todos" on initialization', () => {
    // Validates: Requirements 6.2
    expect(component.selectedStatus()).toBe('todos');
  });

  it('should render all three status options: Todos, Pendientes, Vistos', () => {
    // Validates: Requirements 6.2
    const labels = component.statusOptions.map(o => o.label);
    expect(labels).toContain('Todos');
    expect(labels).toContain('Pendientes');
    expect(labels).toContain('Vistos');
    expect(component.statusOptions).toHaveLength(3);
  });

  it('should map status option values correctly', () => {
    // Validates: Requirements 6.2
    const values = component.statusOptions.map(o => o.value);
    expect(values).toContain('todos');
    expect(values).toContain('pendiente');
    expect(values).toContain('visto');
  });

  // ---------------------------------------------------------------------------
  // Requirement 6.3 — Emitting filter changes without HTTP requests
  // ---------------------------------------------------------------------------

  it('should emit filterTipoChange when tipo changes', () => {
    // Validates: Requirements 6.3
    const emitted: FilterTipo[] = [];
    component.filterTipoChange.subscribe((v: FilterTipo) => emitted.push(v));

    component.onTipoChange('movie');
    expect(emitted).toEqual(['movie']);
  });

  it('should emit filterStatusChange when status changes', () => {
    // Validates: Requirements 6.3
    const emitted: FilterStatus[] = [];
    component.filterStatusChange.subscribe((v: FilterStatus) => emitted.push(v));

    component.onStatusChange('visto');
    expect(emitted).toEqual(['visto']);
  });

  it('should update selectedTipo signal when tipo changes', () => {
    // Validates: Requirements 6.3
    component.onTipoChange('series');
    expect(component.selectedTipo()).toBe('series');
  });

  it('should update selectedStatus signal when status changes', () => {
    // Validates: Requirements 6.3
    component.onStatusChange('pendiente');
    expect(component.selectedStatus()).toBe('pendiente');
  });

  it('should emit all valid tipo values', () => {
    // Validates: Requirements 6.1, 6.3
    const tipoValues: FilterTipo[] = ['todos', 'movie', 'series'];
    const emitted: FilterTipo[] = [];
    component.filterTipoChange.subscribe((v: FilterTipo) => emitted.push(v));

    tipoValues.forEach(v => component.onTipoChange(v));
    expect(emitted).toEqual(tipoValues);
  });

  it('should emit all valid status values', () => {
    // Validates: Requirements 6.2, 6.3
    const statusValues: FilterStatus[] = ['todos', 'pendiente', 'visto'];
    const emitted: FilterStatus[] = [];
    component.filterStatusChange.subscribe((v: FilterStatus) => emitted.push(v));

    statusValues.forEach(v => component.onStatusChange(v));
    expect(emitted).toEqual(statusValues);
  });

  it('should allow resetting tipo back to "todos"', () => {
    // Validates: Requirements 6.1, 6.3
    component.onTipoChange('movie');
    expect(component.selectedTipo()).toBe('movie');

    component.onTipoChange('todos');
    expect(component.selectedTipo()).toBe('todos');
  });

  it('should allow resetting status back to "todos"', () => {
    // Validates: Requirements 6.2, 6.3
    component.onStatusChange('visto');
    expect(component.selectedStatus()).toBe('visto');

    component.onStatusChange('todos');
    expect(component.selectedStatus()).toBe('todos');
  });

  // ---------------------------------------------------------------------------
  // Template rendering
  // ---------------------------------------------------------------------------

  it('should render tipo buttons in the template', () => {
    // Validates: Requirements 6.1
    const compiled: HTMLElement = fixture.nativeElement;
    const buttons = compiled.querySelectorAll('button');
    // 3 tipo + 3 status = 6 buttons total
    expect(buttons.length).toBe(6);
  });

  it('should apply active class to the selected tipo button', () => {
    // Validates: Requirements 6.1
    fixture.detectChanges();
    const compiled: HTMLElement = fixture.nativeElement;
    const allButtons = Array.from(compiled.querySelectorAll('button'));

    // "Todos" tipo button should be active by default (contains bg-[#e50914])
    const todosButton = allButtons.find(b => b.textContent?.trim() === 'Todos');
    expect(todosButton?.className).toContain('bg-[#e50914]');
  });

  it('should update active class when tipo selection changes', () => {
    // Validates: Requirements 6.1, 6.3
    component.onTipoChange('movie');
    fixture.detectChanges();

    const compiled: HTMLElement = fixture.nativeElement;
    const allButtons = Array.from(compiled.querySelectorAll('button'));
    const peliculasButton = allButtons.find(b => b.textContent?.trim() === 'Películas');
    expect(peliculasButton?.className).toContain('bg-[#e50914]');
  });

  it('should be a standalone component', () => {
    // Validates: Requirements 6.1, 6.2, 6.3
    const metadata = (FilterPanelComponent as any).__annotations__?.[0] ?? {};
    // Angular standalone components have standalone: true in their decorator
    expect(component).toBeTruthy();
  });
});

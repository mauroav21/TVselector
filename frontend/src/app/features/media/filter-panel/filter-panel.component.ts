import { Component, EventEmitter, Output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FilterTipo, FilterStatus } from '../../../shared/models/media-item.model';

@Component({
  selector: 'app-filter-panel',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="flex flex-col sm:flex-row sm:items-center gap-4 p-4 bg-[#1a1a2e]/60 rounded-xl border border-white/5 backdrop-blur-sm">
      <!-- Filtro por tipo -->
      <div class="flex items-center gap-3">
        <span class="text-xs font-semibold text-gray-500 uppercase tracking-wider whitespace-nowrap">Tipo</span>
        <div class="flex gap-1.5">
          @for (opt of tipoOptions; track opt.value) {
            <button
              type="button"
              (click)="onTipoChange(opt.value)"
              [class]="getButtonClass(selectedTipo() === opt.value)"
            >
              {{ opt.label }}
            </button>
          }
        </div>
      </div>

      <!-- Divider -->
      <div class="hidden sm:block w-px h-6 bg-white/10"></div>

      <!-- Filtro por status -->
      <div class="flex items-center gap-3">
        <span class="text-xs font-semibold text-gray-500 uppercase tracking-wider whitespace-nowrap">Estado</span>
        <div class="flex gap-1.5">
          @for (opt of statusOptions; track opt.value) {
            <button
              type="button"
              (click)="onStatusChange(opt.value)"
              [class]="getButtonClass(selectedStatus() === opt.value)"
            >
              {{ opt.label }}
            </button>
          }
        </div>
      </div>
    </div>
  `,
})
export class FilterPanelComponent {
  @Output() filterTipoChange = new EventEmitter<FilterTipo>();
  @Output() filterStatusChange = new EventEmitter<FilterStatus>();

  selectedTipo = signal<FilterTipo>('todos');
  selectedStatus = signal<FilterStatus>('todos');

  readonly tipoOptions: { label: string; value: FilterTipo }[] = [
    { label: 'Todos', value: 'todos' },
    { label: 'Películas', value: 'movie' },
    { label: 'Series', value: 'series' },
  ];

  readonly statusOptions: { label: string; value: FilterStatus }[] = [
    { label: 'Todos', value: 'todos' },
    { label: 'Pendientes', value: 'pendiente' },
    { label: 'Vistos', value: 'visto' },
  ];

  onTipoChange(value: FilterTipo): void {
    this.selectedTipo.set(value);
    this.filterTipoChange.emit(value);
  }

  onStatusChange(value: FilterStatus): void {
    this.selectedStatus.set(value);
    this.filterStatusChange.emit(value);
  }

  getButtonClass(isActive: boolean): string {
    const base =
      'px-3.5 py-1.5 rounded-full text-sm font-medium transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-[#1a1a2e]';
    if (isActive) {
      return `${base} bg-[#e50914] text-white shadow-md shadow-[#e50914]/20 focus:ring-[#e50914]`;
    }
    return `${base} bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white focus:ring-gray-500`;
  }
}

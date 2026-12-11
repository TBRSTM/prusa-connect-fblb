// A month of a two-printer farm, for this screen's stories and its test.
import type { JobWeightsAnswer } from './types';

export const MONTH_OF_A_FARM: JobWeightsAnswer = {
  prints: 14,
  grams: 1265.5,
  devices: [
    { device_id: 'prn-rack-3', prints: 9, grams: 930.25 },
    { device_id: 'prn-core', prints: 5, grams: 335.25 },
  ],
  categories: [
    {
      project_type: 'business',
      filament_owner: 'business',
      prints: 10,
      grams: 1100,
    },
    {
      project_type: 'personal',
      filament_owner: 'personal',
      prints: 3,
      grams: 150.5,
    },
    { project_type: '', filament_owner: '', prints: 1, grams: 15 },
  ],
};

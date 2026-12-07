// The phone's Quests tab (design 4.1, 4.3): the Journey page as a full-screen tab under the strip tile, no sheet. The same view as the
// quest-board drawer (panels/journey/panel.js); on a desktop layout this panel is not placed.
import { mountJourney } from '../journey/panel.js';

export function mount(root, ctx) { return mountJourney(root, ctx, true); }

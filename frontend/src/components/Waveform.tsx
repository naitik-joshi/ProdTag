import {core} from '../../wailsjs/go/models';
import {clock} from '../lib/format';

const SLOTS = 48;
const MIDDLE = 32;
const WIDTH = 5;

/**
 * Recent commands drawn like a clip: successes rise, failures dip, and longer
 * commands are taller. Empty slots are dots, so it also reads when new.
 */
export function Waveform({activity}: {activity: core.RecentEventRecord[]}) {
  const records = activity.slice(0, SLOTS).reverse();
  const empty = SLOTS - records.length;
  return (
    <svg width="100%" height={MIDDLE * 2} role="img" aria-label={`${records.length} recent commands, newest on the right`}>
      {/* Positions are percentages, so bars keep their shape at any width. */}
      <g transform={`translate(${-WIDTH / 2} 0)`}>
        {Array.from({length: SLOTS}, (_, slot) => {
          const x = `${((slot + 0.5) / SLOTS) * 100}%`;
          const record = records[slot - empty];
          if (!record) return <rect key={slot} x={x} y={MIDDLE - WIDTH / 2} width={WIDTH} height={WIDTH} rx={WIDTH / 2} className="fill-deck-line" />;
          const failed = record.event.eventType.endsWith('_failure');
          // A log scale keeps a 2-second test and a 10-minute build on one chart.
          const height = Math.min(MIDDLE, 9 + 5.5 * Math.log10(1 + (record.event.durationMs ?? 0) / 50));
          return (
            <rect key={slot} x={x} y={failed ? MIDDLE : MIDDLE - height} width={WIDTH} height={height} rx={WIDTH / 2} fill={failed ? '#e0705f' : 'var(--accent)'}>
              <title>{`${record.event.command || 'Test event'}, ${clock(record.timestamp)}`}</title>
            </rect>
          );
        })}
      </g>
    </svg>
  );
}

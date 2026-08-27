import {Badge} from '../components/Badge';
import {CollapsibleSection} from '../components/CollapsibleSection';
import {PathList} from '../components/PathList';
import {StatCard} from '../components/StatCard';
import {AgentStatus, AppConfig, AppDataPaths} from '../types/app';

export function DashboardPage({config, paths}: {config: AppConfig; paths: AppDataPaths | null}) {
  const [agent, setAgent] = useState<AgentStatus | null>(null);
  const enabledRules = config.rules.filter((rule) => rule.enabled).length;
  const installedShells = Object.values(config.integrations).filter((integration) => integration.installed).length;
  const active = config.listening && config.eventEngineEnabled;
  useEffect(() => { GetAgentStatus().then((value) => setAgent(value as AgentStatus)).catch(() => setAgent(null)); }, [config.updatedAt]);

  return (
    <div className="space-y-6">
      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        <StatCard label="ProdTag" value={active ? config.muted ? 'Muted' : 'Active' : 'Paused'} detail={active ? 'Rules can respond to incoming events.' : 'Listening or rule evaluation is paused.'} tone={active ? config.muted ? 'amber' : 'green' : 'amber'} />
        <StatCard label="Agent" value={agent?.running ? 'Running' : 'Stopped'} detail={agent?.running ? 'Works while this window is closed.' : 'Helper fallback remains available.'} tone={agent?.running ? 'green' : 'amber'} />
        <StatCard label="Shell setup" value={installedShells > 0 ? `${installedShells}/3` : 'None'} detail="Installed terminal integrations." />
        <StatCard label="Rules" value={`${enabledRules}/${config.rules.length}`} detail="Enabled and total rules." />
        <StatCard label="Sounds" value={config.sounds.length} detail={`${config.playlists.length} playlist${config.playlists.length === 1 ? '' : 's'}.`} />
      </section>

      <CollapsibleSection
        action={<Badge tone="green">Ready</Badge>}
        title="Local app data"
        description="ProdTag has created folders for config, sounds, processed playback files, and logs."
      >
        {paths && <PathList paths={paths} />}
      </CollapsibleSection>
    </div>
  );
}
import {useEffect, useState} from 'react';
import {GetAgentStatus} from '../../wailsjs/go/main/App';

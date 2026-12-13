<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.

  import { bolotaPalettes } from '../lib/bolota-box';
  import { cast, folds, interaction, warmth } from '../lib/studio';
  import '../styles/elements/studio-hero.css';
  import AmbientSky from './AmbientSky.svelte';
  import Bolota from './Bolota.svelte';
  import FooterSky from './FooterSky.svelte';
</script>

<div class="header-sky"><AmbientSky position="contained" stillStars {warmth} /></div>
<div class="studio-sky" aria-hidden="true"><FooterSky /></div>
<div class="starfield portrait" aria-hidden="true">
  <div class="aurora">
    {#each folds as fold (fold.style)}
      <div class="fold" style={fold.style}>
        <div class="veil"></div>
        {#each fold.dust as position (position)}
          <span class="dust" style={position}></span>
        {/each}
      </div>
    {/each}
  </div>
  {#each cast as actor (actor.name)}
    <Bolota
      name={actor.name}
      size={actor.size}
      palette={bolotaPalettes[actor.tone]}
      expression={actor.pose}
      staticExpression={actor.expression}
      class="mascot {actor.pose}"
      viewBox="0 0 100 100"
      {...interaction}
    />
  {/each}
</div>

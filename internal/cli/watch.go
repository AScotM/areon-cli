// SPDX-License-Identifier: GPL-3.0-or-later
package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"areon-cli/internal/astro"
)

// watchClock emits one record immediately and then one record per interval.
// No screen clearing or terminal escape sequences are used, so redirection
// and remote terminal sessions behave predictably. JSON watch output is NDJSON.
func watchClock(ctx context.Context, out io.Writer, cfg options, now func() time.Time) error {
	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()

	for sample := 0; ; sample++ {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		epoch := now().UTC()
		if err := astro.ValidateObservation(epoch); err != nil {
			return err
		}
		clock, err := astro.MarsTime(epoch, cfg.longitude)
		if err != nil {
			return err
		}

		if cfg.format == "json" {
			err = outputJSON(out, clockReport{astro.Model, clock}, false)
		} else {
			_, err = fmt.Fprintf(out, "%s  MTC %s  LMST %s  LTST %s  MSD %.6f  Ls %.2f°\n",
				clock.EpochUTC.Format(time.RFC3339), clock.MTC, clock.LMST, clock.LTST,
				clock.MarsSolDate, clock.SolarLongitude)
		}
		if err != nil {
			return err
		}
		if cfg.samples > 0 && sample+1 >= cfg.samples {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

package node

import (
	"context"
	"errors"
	"time"
)

func (n *Node) StartBlockProducer(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if n.MempoolSize() == 0 {
				continue
			}

			err := n.ProduceBlock()
			if err != nil && !errors.Is(err, ErrEmptyMempool) {
				// Produksi blok gagal; node tetap berjalan.
				continue
			}
		}
	}
}

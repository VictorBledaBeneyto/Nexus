package websocket

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var Metrics = newMetrics()

type metrics struct {
	activeConnections   prometheus.Gauge
	messagesSent        *prometheus.CounterVec
	deliveryDuration    prometheus.Histogram
	redisPubSubLag      prometheus.Histogram
}

func newMetrics() *metrics {
	return &metrics{
		activeConnections: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "pulsar_ws_connections_active",
			Help: "Number of active WebSocket connections.",
		}),
		messagesSent: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "pulsar_messages_sent_total",
			Help: "Total number of messages sent, labelled by channel_type.",
		}, []string{"channel_type"}),
		deliveryDuration: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "pulsar_message_delivery_duration_seconds",
			Help:    "End-to-end message delivery latency in seconds.",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 12),
		}),
		redisPubSubLag: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "pulsar_redis_pubsub_lag_seconds",
			Help:    "Time from Redis publish to local hub delivery.",
			Buckets: prometheus.ExponentialBuckets(0.0001, 2, 14),
		}),
	}
}

func RecordConnection(delta float64)          { Metrics.activeConnections.Add(delta) }
func RecordMessageSent(channelType string)    { Metrics.messagesSent.WithLabelValues(channelType).Inc() }
func RecordDeliveryDuration(seconds float64) { Metrics.deliveryDuration.Observe(seconds) }
func RecordPubSubLag(seconds float64)        { Metrics.redisPubSubLag.Observe(seconds) }

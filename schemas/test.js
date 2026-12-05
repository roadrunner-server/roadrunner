import $RefParser from "@apidevtools/json-schema-ref-parser";
import Ajv2019 from "ajv/dist/2019.js"
import fs from 'fs';
import yaml from 'js-yaml';

// Conditional rules require properties from the parent schema. See https://ajv.js.org/strict-mode.html#defined-required-properties
const ajv = new Ajv2019({
	strict: true,
	strictRequired: false,
	allErrors: true,
	loadSchema: (url) => $RefParser.parse(url),
});
const validator = await ajv.compileAsync(await $RefParser.parse('./config/3.0.schema.json'));

const data = fs.readFileSync('../.rr.yaml', 'utf-8');
const format = { format: '%time% %message%', time_format: '15:04:05' };
const fileOptions = { file_logger_options: { max_size: 10 } };
const brokers = ['127.0.0.1:9092'];
const cases = [
	{ name: 'no logs section', config: { version: '3' }, valid: true },
	{ name: 'global log format', config: { version: '3', logs: format }, valid: true },
	{ name: 'channel log format', config: { version: '3', logs: { channels: { http: format } } }, valid: true },
	{ name: 'removed global file options', config: { version: '3', logs: fileOptions }, valid: false },
	{ name: 'removed channel file options', config: { version: '3', logs: { channels: { http: fileOptions } } }, valid: false },
	{ name: 'flat AMQP address', config: { version: '3', amqp: { addr: 'amqp://localhost:5672/' } }, valid: false },
	{ name: 'Kafka TLS with a root CA', config: { version: '3', kafka: { brokers, tls: { root_ca: '/ssl/ca.crt' } } }, valid: true },
	{ name: 'Kafka TLS with only a key', config: { version: '3', kafka: { brokers, tls: { key: '/ssl/key.pem' } } }, valid: false },
	{ name: 'Kafka pipeline with group timing, balancers, pipelining_strategy, and max_poll_interval', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', instance_id: 'pod-0', session_timeout: '120s', rebalance_timeout: '60s', heartbeat_interval: '10s', balancers: ['cooperative_sticky', 'range'] }, consumer_options: { topics: ['events'], pipelining_strategy: 'Serial', max_poll_interval: '30s' } } } } } }, valid: true },
	{ name: 'Kafka pipeline with unknown balancer', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', balancers: ['invalid'] }, consumer_options: { topics: ['events'] } } } } } }, valid: false },
	{ name: 'Kafka pipeline with empty balancers', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', balancers: [] }, consumer_options: { topics: ['events'] } } } } } }, valid: false },
	{ name: 'Redis Jobs pipeline', config: { version: '3', redis: {}, jobs: { pipelines: { mail: { driver: 'redis', config: { queue: 'mail', visibility_timeout: '2m' } } } } }, valid: true },
	{ name: 'Redis Jobs negative prefetch', config: { version: '3', redis: {}, jobs: { pipelines: { mail: { driver: 'redis', config: { prefetch: -1 } } } } }, valid: false },
	{ name: 'Temporal worker heartbeat, interceptors, data converters, and lambda', config: { version: '3', temporal: { worker_heartbeat_interval: '30s', interceptors: ['otel'], data_converters: ['json/custom'], lambda: { graceful_timeout: '5s', shutdown_buffer: '6s' } } }, valid: true },
	{ name: 'Temporal external S3 storage', config: { version: '3', temporal: { external_storage: { driver: 's3', payload_size_threshold: 262144, s3: { bucket: 'temporal-payloads', region: 'us-east-1', endpoint: 'http://127.0.0.1:9000', force_path_style: true, key: 'key', secret: 'secret' } } } }, valid: true },
	{ name: 'Temporal external S3 storage without s3 block', config: { version: '3', temporal: { external_storage: { driver: 's3' } } }, valid: false },
	{ name: 'Temporal external custom storage with s3 block', config: { version: '3', temporal: { external_storage: { driver: 'custom-storage', s3: { bucket: 'temporal-payloads' } } } }, valid: false },
	{ name: 'Temporal external S3 storage with key only', config: { version: '3', temporal: { external_storage: { driver: 's3', s3: { bucket: 'temporal-payloads', key: 'only-key' } } } }, valid: false },
	{ name: 'Temporal external S3 storage with invalid endpoint', config: { version: '3', temporal: { external_storage: { driver: 's3', s3: { bucket: 'temporal-payloads', endpoint: 'ftp://invalid' } } } }, valid: false },
	{ name: '.rr.yaml', config: yaml.load(data), valid: true },
];

for (const { name, config, valid } of cases) {
	if (validator(config) !== valid) {
		throw new Error(`${name}: expected valid=${valid}, errors: ${JSON.stringify(validator.errors, null, 2)}`);
	}
}

console.log('No errors found in schemas.');

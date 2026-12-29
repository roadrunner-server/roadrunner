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
	{ name: 'AMQP 1.0 separate sender and receiver links', config: { version: '3', amqp1: { rabbit: { addr: 'amqp://localhost:5672', hostname: 'vhost:/' } }, jobs: { pipelines: { tasks: { driver: 'amqp1', config: { connection: 'rabbit', sender: { address: '/exchanges/app/tasks' }, receiver: { address: '/queues/tasks' } } } } } }, valid: true },
	{ name: 'AMQP 1.0 connection without broker address', config: { version: '3', amqp1: { broker: { hostname: 'vhost:/' } } }, valid: false },
	{ name: 'AMQP 1.0 pipeline without address or links', config: { version: '3', amqp1: { broker: { addr: 'amqp://localhost:5672' } }, jobs: { pipelines: { tasks: { driver: 'amqp1', config: { connection: 'broker' } } } } }, valid: false },
	{ name: 'Kafka TLS with a root CA', config: { version: '3', kafka: { brokers, tls: { root_ca: '/ssl/ca.crt' } } }, valid: true },
	{ name: 'Kafka TLS with only a key', config: { version: '3', kafka: { brokers, tls: { key: '/ssl/key.pem' } } }, valid: false },
	{ name: 'Kafka pipeline with group timing, balancers, pipelining_strategy, and max_poll_interval', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', instance_id: 'pod-0', session_timeout: '120s', rebalance_timeout: '60s', heartbeat_interval: '10s', balancers: ['cooperative_sticky', 'range'] }, consumer_options: { topics: ['events'], pipelining_strategy: 'Serial', max_poll_interval: '30s' } } } } } }, valid: true },
	{ name: 'Kafka pipeline with unknown balancer', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', balancers: ['invalid'] }, consumer_options: { topics: ['events'] } } } } } }, valid: false },
	{ name: 'Kafka pipeline with empty balancers', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { group_options: { group_id: 'g1', balancers: [] }, consumer_options: { topics: ['events'] } } } } } }, valid: false },
	{ name: 'Kafka pipeline with retry_on_fail', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { consumer_options: { topics: ['events'], retry_on_fail: { max_retries: 3, delay: '5s' } } } } } } }, valid: true },
	{ name: 'Kafka pipeline with retry_on_fail zero max_retries rejected', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { consumer_options: { topics: ['events'], retry_on_fail: { max_retries: 0 } } } } } } }, valid: false },
	{ name: 'Kafka pipeline with retry_on_fail missing max_retries rejected', config: { version: '3', kafka: { brokers }, jobs: { pipelines: { events: { driver: 'kafka', config: { consumer_options: { topics: ['events'], retry_on_fail: { delay: '5s' } } } } } } }, valid: false },
	{ name: 'Redis Jobs pipeline', config: { version: '3', redis: {}, jobs: { pipelines: { mail: { driver: 'redis', config: { queue: 'mail', visibility_timeout: '2m' } } } } }, valid: true },
	{ name: 'Redis Jobs negative prefetch', config: { version: '3', redis: {}, jobs: { pipelines: { mail: { driver: 'redis', config: { prefetch: -1 } } } } }, valid: false },
	{ name: 'Temporal worker heartbeat, interceptors, data converters, and lambda', config: { version: '3', temporal: { worker_heartbeat_interval: '30s', interceptors: ['otel'], data_converters: ['json/custom'], lambda: { graceful_timeout: '5s', shutdown_buffer: '6s' } } }, valid: true },
	{ name: 'Temporal disable_activity_workers, flat Prometheus metrics, and TLS use_h2c', config: { version: '3', temporal: { disable_activity_workers: true, metrics: { driver: 'prometheus', address: '127.0.0.1:9091', type: 'histogram', prefix: 'app_' }, tls: { use_h2c: true } } }, valid: true },
	{ name: 'Temporal TLS with root CA only', config: { version: '3', temporal: { tls: { root_ca: '/ssl/ca.crt' } } }, valid: true },
	{ name: 'Temporal TLS with key only rejected', config: { version: '3', temporal: { tls: { key: '/ssl/key.pem' } } }, valid: false },
	{ name: 'Temporal negative cache_size rejected', config: { version: '3', temporal: { cache_size: -1 } }, valid: false },
	{ name: 'Temporal statsd metrics without driver rejected', config: { version: '3', temporal: { metrics: { statsd: { host_port: '127.0.0.1:8125' } } } }, valid: false },
	{ name: 'Temporal statsd metrics with driver', config: { version: '3', temporal: { metrics: { driver: 'statsd', statsd: { flush_interval: '300ms', flush_bytes: 0 } } } }, valid: true },
	{ name: 'Temporal statsd negative flush_bytes rejected', config: { version: '3', temporal: { metrics: { driver: 'statsd', statsd: { flush_bytes: -1 } } } }, valid: false },
	{ name: 'Temporal external S3 storage', config: { version: '3', temporal: { external_storage: { driver: 's3', payload_size_threshold: 262144, s3: { bucket: 'temporal-payloads', region: 'us-east-1', endpoint: 'http://127.0.0.1:9000', force_path_style: true, key: 'key', secret: 'secret' } } } }, valid: true },
	{ name: 'Temporal external S3 storage without s3 block', config: { version: '3', temporal: { external_storage: { driver: 's3' } } }, valid: false },
	{ name: 'Temporal external custom storage with s3 block', config: { version: '3', temporal: { external_storage: { driver: 'custom-storage', s3: { bucket: 'temporal-payloads' } } } }, valid: false },
	{ name: 'Temporal external S3 storage with key only', config: { version: '3', temporal: { external_storage: { driver: 's3', s3: { bucket: 'temporal-payloads', key: 'only-key' } } } }, valid: false },
	{ name: 'Temporal external S3 storage with invalid endpoint', config: { version: '3', temporal: { external_storage: { driver: 's3', s3: { bucket: 'temporal-payloads', endpoint: 'ftp://invalid' } } } }, valid: false },
	{
		name: 'Multi-address string and array configs',
		config: {
			version: '3',
			rpc: { listen: ['tcp://127.0.0.1:6001', 'unix:///var/run/rr-rpc.sock'] },
			metrics: { address: ['127.0.0.1:2112', '[::1]:2112'] },
			status: { address: ['127.0.0.1:2114', '[::1]:2114'] },
			centrifuge: { proxy_address: ['tcp://127.0.0.1:30000', 'unix:///var/run/rr-centrifuge.sock'] },
			grpc: { listen: ['tcp://127.0.0.1:9001', 'tcp://[::1]:9001'], proto: ['service.proto'] },
			fileserver: { address: ['127.0.0.1:10101', '[::1]:10101'], serve: [{ prefix: '/' }] },
			http: {
				address: ['127.0.0.1:8080', '[::1]:8080'],
				ssl: { address: ['127.0.0.1:443', '[::1]:443'], key: '/ssl/key.pem', cert: '/ssl/cert.crt' },
				fcgi: { address: ['tcp://127.0.0.1:7921', 'unix:///var/run/rr-fcgi.sock'] },
				http3: { address: ['127.0.0.1:8443', '[::1]:8443'], key: '/ssl/key.pem', cert: '/ssl/cert.crt' },
			},
		},
		valid: true,
	},
	{
		name: 'Multi-address empty arrays allowed on defaulted or optional fields',
		config: {
			version: '3',
			rpc: { listen: [] },
			metrics: { address: [] },
			centrifuge: { proxy_address: [] },
			http: {
				address: [],
				ssl: { address: [], key: '/ssl/key.pem', cert: '/ssl/cert.crt' },
			},
		},
		valid: true,
	},
	{ name: 'Empty grpc.listen array rejected', config: { version: '3', grpc: { listen: [], proto: ['service.proto'] } }, valid: false },
	{ name: 'Empty status.address array rejected', config: { version: '3', status: { address: [] } }, valid: false },
	{ name: 'Empty fileserver.address array rejected', config: { version: '3', fileserver: { address: [], serve: [{ prefix: '/' }] } }, valid: false },
	{ name: 'Empty http.fcgi.address array rejected', config: { version: '3', http: { fcgi: { address: [] } } }, valid: false },
	{ name: 'Empty http.http3.address array rejected', config: { version: '3', http: { http3: { address: [] } } }, valid: false },
	{ name: 'Duplicate http.address array items rejected', config: { version: '3', http: { address: ['127.0.0.1:8080', '127.0.0.1:8080'] } }, valid: false },
	{ name: 'Non-string http.address item rejected', config: { version: '3', http: { address: ['127.0.0.1:8080', 8080] } }, valid: false },
	{ name: 'HTTP compression defaults', config: { version: '3', http: { middleware: ['compression'] } }, valid: true },
	{ name: 'HTTP compression subset', config: { version: '3', http: { middleware: ['compression'], compression: { encodings: ['br', 'zstd'] } } }, valid: true },
	{ name: 'HTTP gzip only', config: { version: '3', http: { middleware: ['compression'], compression: { encodings: ['gzip'] } } }, valid: true },
	{ name: 'HTTP empty encodings rejected', config: { version: '3', http: { compression: { encodings: [] } } }, valid: false },
	{ name: 'HTTP duplicate encoding rejected', config: { version: '3', http: { compression: { encodings: ['br', 'br'] } } }, valid: false },
	{ name: 'HTTP unknown encoding rejected', config: { version: '3', http: { compression: { encodings: ['deflate'] } } }, valid: false },
	{ name: 'HTTP standalone gzip rejected', config: { version: '3', http: { middleware: ['gzip'] } }, valid: false },
	{ name: 'HTTP standalone zstd rejected', config: { version: '3', http: { middleware: ['zstd'] } }, valid: false },
	{ name: 'HTTP JWT valid symmetric config', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', strip_token: true, attributes: { jwt_sub: 'sub' }, headers: { 'X-Auth-Sub': 'sub' } } } }, valid: true },
	{ name: 'HTTP JWT valid remote JWKS config', config: { version: '3', http: { middleware: ['headers', 'jwt'], jwt: { algorithms: ['RS256', 'EdDSA'], jwks_uri: 'https://auth.example.com/.well-known/jwks.json', jwks_timeout: '5s', mode: 'optional', include_paths: ['/api/**'], skip_paths: ['/api/health'] } } }, valid: true },
	{ name: 'HTTP JWT missing key source rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'] } } }, valid: false },
	{ name: 'HTTP JWT multiple key sources rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['RS256'], public_key: 'pem', jwks_uri: 'https://auth.example.com/jwks.json' } } }, valid: false },
	{ name: 'HTTP JWT alg none rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['none'], secret: 'test-secret' } } }, valid: false },
	{ name: 'HTTP JWT jwks_timeout without jwks_uri rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', jwks_timeout: '5s' } } }, valid: false },
	{ name: 'HTTP JWT rr_parsed_body attribute rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', attributes: { rr_parsed_body: 'sub' } } } }, valid: false },
	{ name: 'HTTP JWT uppercase attribute key rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', attributes: { JwtSub: 'sub' } } } }, valid: false },
	{ name: 'HTTP JWT secret with RS256 rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['RS256'], secret: 'test-secret' } } }, valid: false },
	{ name: 'HTTP JWT jwks_uri with HS256 rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], jwks_uri: 'https://auth.example.com/jwks.json' } } }, valid: false },
	{ name: 'HTTP JWT hostless jwks_uri rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['RS256'], jwks_uri: 'https:///' } } }, valid: false },
	{ name: 'HTTP JWT whitespace issuer rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', issuers: ['   '] } } }, valid: false },
	{ name: 'HTTP JWT default claims_attribute collision rejected', config: { version: '3', http: { middleware: ['jwt'], jwt: { algorithms: ['HS256'], secret: 'test-secret', attributes: { jwt_claims: 'sub' } } } }, valid: false },
	{ name: 'AMQP pipeline with string, integer, and boolean consumer_args', config: { version: '3', amqp: { default: { addr: 'amqp://127.0.0.1:5672' } }, jobs: { pipelines: { events: { driver: 'amqp', config: { connection: 'default', queue: { name: 'events', consumer_args: { 'x-stream-offset': 'first', 'x-max-length': 1000, 'x-single-active-consumer': true } } } } } } }, valid: true },
	{ name: 'AMQP pipeline with empty consumer_args rejected', config: { version: '3', amqp: { default: { addr: 'amqp://127.0.0.1:5672' } }, jobs: { pipelines: { events: { driver: 'amqp', config: { connection: 'default', queue: { name: 'events', consumer_args: {} } } } } } }, valid: false },
	{ name: 'AMQP pipeline with float consumer_args value rejected', config: { version: '3', amqp: { default: { addr: 'amqp://127.0.0.1:5672' } }, jobs: { pipelines: { events: { driver: 'amqp', config: { connection: 'default', queue: { name: 'events', consumer_args: { 'x-val': 1.5 } } } } } } }, valid: false },
	{ name: 'AMQP pipeline with array consumer_args value rejected', config: { version: '3', amqp: { default: { addr: 'amqp://127.0.0.1:5672' } }, jobs: { pipelines: { events: { driver: 'amqp', config: { connection: 'default', queue: { name: 'events', consumer_args: { 'x-val': ['first'] } } } } } } }, valid: false },
	{ name: '.rr.yaml', config: yaml.load(data), valid: true },
];

for (const { name, config, valid } of cases) {
	if (validator(config) !== valid) {
		throw new Error(`${name}: expected valid=${valid}, errors: ${JSON.stringify(validator.errors, null, 2)}`);
	}
}

console.log('No errors found in schemas.');

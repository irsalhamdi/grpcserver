import grpc from 'k6/net/grpc';
import { check } from 'k6';
import { Rate } from 'k6/metrics';

const client = new grpc.Client();
const errorRate = new Rate('errors');

client.load(['../proto'], 'greeter.proto');

export let options = {
  vus: 50,
  duration: '30s',
  thresholds: { errors: ['rate<0.01'] },
};

let connected = false;

export default function () {
  if (!connected) {
    client.connect('127.0.0.1:50051', { plaintext: true });
    connected = true;
  }

  const payload = { name: `Irsal-${__VU}-${__ITER}` };
  const res = client.invoke('greeter.Greeter/SayHello', payload);

  const ok = check(res, {
    'status is OK': (r) => r && r.status === grpc.StatusOK,
    'got message': (r) => r && r.message && r.message.message && r.message.message.includes('Halo'),
  });

  if (!ok) errorRate.add(1);
}

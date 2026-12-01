import { http, HttpResponse } from 'msw'

export const mockAttempts = [
    {
        id: 1,
        address: '1.2.3.4:54321',
        network: 'tcp',
        message: 'SSH-2.0-OpenSSH_8.0',
        country: 'China',
        city: 'Beijing',
        created_at: new Date().toISOString(),
    },
    {
        id: 2,
        address: '1.2.3.4:54322',
        network: 'tcp',
        message: 'SSH-2.0-libssh',
        country: 'China',
        city: 'Shanghai',
        created_at: new Date().toISOString(),
    },
    {
        id: 3,
        address: '5.6.7.8:12345',
        network: 'tcp',
        message: '',
        country: 'US',
        city: 'New York',
        created_at: new Date().toISOString(),
    },
]

export const handlers = [
    http.get('/api/attempts', () => HttpResponse.json(mockAttempts)),

    http.delete('/api/attempt/:id', () => new HttpResponse(null, { status: 204 })),

    http.delete('/api/attempts', () => new HttpResponse(null, { status: 204 })),
]

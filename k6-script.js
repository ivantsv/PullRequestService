import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
    stages: [
        { duration: '5s', target: 10 },
        { duration: '20s', target: 10 },
        { duration: '5s', target: 0 },
    ],
    thresholds: {
        http_req_failed: ['rate<0.001'],
        http_req_duration: ['p(95)<300'],
    },
};

const BASE_URL = 'http://localhost:8080';

function randomString(length) {
    const chars = 'abcdefghijklmnopqrstuvwxyz0123456789';
    let res = '';
    for (let i = 0; i < length; i++) {
        res += chars.charAt(Math.floor(Math.random() * chars.length));
    }
    return res;
}

export function setup() {
    const teamName = `loadtest_${randomString(6)}`;
    const members = [
        { user_id: `${teamName}_u1`, username: "LoadUser1", is_active: true },
        { user_id: `${teamName}_u2`, username: "LoadUser2", is_active: true },
        { user_id: `${teamName}_u3`, username: "LoadUser3", is_active: true },
        { user_id: `${teamName}_u4`, username: "LoadUser4", is_active: true },
        { user_id: `${teamName}_u5`, username: "LoadUser5", is_active: true },
    ];

    const payload = JSON.stringify({
        team_name: teamName,
        members: members
    });

    const params = { headers: { 'Content-Type': 'application/json' } };
    const res = http.post(`${BASE_URL}/team/add`, payload, params);

    check(res, { 'Setup: Team created': (r) => r.status === 201 });

    return { teamName: teamName, authorId: members[0].user_id };
}

export default function (data) {
    const params = { headers: { 'Content-Type': 'application/json' } };

    const resGet = http.get(`${BASE_URL}/team/get?team_name=${data.teamName}`);
    check(resGet, { 'GET status is 200': (r) => r.status === 200 });

    const prID = `pr_${randomString(10)}`;
    const payloadPR = JSON.stringify({
        pull_request_id: prID,
        pull_request_name: "Load Test PR",
        author_id: data.authorId
    });

    const resPost = http.post(`${BASE_URL}/pullRequest/create`, payloadPR, params);

    check(resPost, {
        'POST PR status is 201': (r) => r.status === 201,
        'PR assigned reviewers': (r) => r.json('pr.assigned_reviewers').length > 0
    });

    sleep(1);
}
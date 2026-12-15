<?php

/**
 * Echoes RoadRunner PSR-7 attributes and headers as JSON for JWT middleware E2E checks.
 */

use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;

function handleRequest(ServerRequestInterface $req, ResponseInterface $resp): ResponseInterface
{
    $body = json_encode([
        'attributes' => (object) $req->getAttributes(),
        'headers' => (object) $req->getHeaders(),
    ], JSON_THROW_ON_ERROR);

    $resp->getBody()->write($body);
    return $resp
        ->withStatus(200)
        ->withHeader('Content-Type', 'application/json');
}

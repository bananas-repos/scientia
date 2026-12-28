<?php
/**
 * scientia
 *
 * Copyright 2023 - 2026 Johannes Keßler
 *
 * https://www.bananas-playground.net/projekt/scientia/
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see http://www.gnu.org/licenses/gpl-3.0.
 */

/**
 * edit endpoint. Accepts only PUT and returns information about its status
 */

mb_http_output('UTF-8');
mb_internal_encoding('UTF-8');
ini_set('error_reporting',-1); // E_ALL & E_STRICT

## check request
$_urlToParse = filter_var($_SERVER['QUERY_STRING'],FILTER_UNSAFE_RAW, FILTER_FLAG_STRIP_LOW);
if(!empty($_urlToParse)) {
    # see http://de2.php.net/manual/en/regexp.reference.unicode.php
    if(preg_match('/[\p{C}\p{M}\p{Sc}\p{Sk}\p{So}\p{Zl}\p{Zp}]/u',$_urlToParse) === 1) {
        die('Malformed request. Make sure you know what you are doing.');
    }
}

## config
require_once('config/config.php');

## set the error reporting
ini_set('log_errors',true);
if(DEBUG === true) {
    ini_set('display_errors',true);
}
else {
    ini_set('display_errors',false);
}

# time settings
date_default_timezone_set(TIMEZONE);

# required libs
require_once('lib/summoner.class.php');

# default response
$contentType = 'Content-Type: application/json; charset=utf-8';
$httpResponseCode = 200;
$contentBody = array (
    'message' => '',
    'status' => $httpResponseCode
);

if(DEBUG) Summoner::sysLog("[DEBUG] Dump SERVER ".Summoner::cleanForLog($_SERVER));
$_update = false;
$filteredData = '';
$filteredId = '';
if ($_SERVER['REQUEST_METHOD'] === 'PUT' && $_SERVER['CONTENT_TYPE'] === 'application/json; charset=UTF-8') {
    $payload = json_decode(file_get_contents('php://input'), true);
    if(DEBUG) Summoner::sysLog("[DEBUG] Dump payload ".Summoner::cleanForLog($payload));
    if(!empty($payload)) {
        if(!empty($payload['asl']) && !empty($payload['data']) && isset(UPLOAD_SECRET[$payload['asl']])) {
            if(DEBUG) Summoner::sysLog("[DEBUG] Valid payload so far");
            $filteredData = filter_var($payload['data']['body'],FILTER_SANITIZE_FULL_SPECIAL_CHARS);
            $filteredId = filter_var($payload['data']['ident'],FILTER_SANITIZE_FULL_SPECIAL_CHARS);
            if(!empty($filteredData) && !empty($filteredId)) {
                if(DEBUG) Summoner::sysLog("[DEBUG] Validated payload");
                $_update = true;
            }
        } else {
            $httpResponseCode = 401;
            $contentBody = array(
                'message' => 'Can not authenticate',
                'status' => $httpResponseCode
            );
        }
    } else {
        $httpResponseCode = 400;
        $contentBody = array(
            'message' => 'Invalid payload',
            'status' => $httpResponseCode
        );
    }
}

## break here if something is wrong
if($_update === false) {
    header('X-PROVIDED-BY: scientia');
    header($contentType);
    http_response_code($httpResponseCode);
    echo json_encode($contentBody);
    exit();
}

## DB connection
$DB = new mysqli(DB_HOST, DB_USERNAME,DB_PASSWORD, DB_NAME);
if ($DB->connect_errno) exit('Can not connect to MySQL Server');
$DB->set_charset("utf8mb4");
$DB->query("SET collation_connection = 'utf8mb4_0900_ai_ci'");
$driver = new mysqli_driver();

require_once 'lib/entry.class.php';
$Entry = new Entry($DB);
$do = $Entry->update($filteredData, $filteredId);
if(!empty($do)) {
    if(DEBUG) Summoner::sysLog("[DEBUG] Updated entry ".Summoner::cleanForLog($filteredId)." with ".Summoner::cleanForLog($filteredData));
    $contentBody['message'] = "Success";
}
else {
    if(DEBUG) Summoner::sysLog("[DEBUG] Can not update entry ".Summoner::cleanForLog($filteredData)." ".Summoner::cleanForLog($filteredId));
    Summoner::sysLog("[ERROR] Can not update entry.");
    $httpResponseCode = 500;
    $contentBody['message'] = "Something went wrong.";
    $contentBody['status'] = $httpResponseCode;
}

# return
header('X-PROVIDED-BY: scientia');
header($contentType);
http_response_code($httpResponseCode);
echo json_encode($contentBody);
$DB->close();

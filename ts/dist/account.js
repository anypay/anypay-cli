"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.loadCredentials = exports.logout = exports.saveAccountCredentials = void 0;
const homedir = require('os').homedir();
const defaultOptions = {
    configDirectory: `${homedir}/.anypay`
};
const fs_1 = require("fs");
async function saveAccountCredentials(json) {
    const directory = defaultOptions.configDirectory;
    const configFilePath = `${directory}/auth.json`;
    if (!(0, fs_1.existsSync)(directory)) {
        (0, fs_1.mkdirSync)(directory);
    }
    (0, fs_1.writeFileSync)(configFilePath, JSON.stringify(json, null, 2));
    return json;
}
exports.saveAccountCredentials = saveAccountCredentials;
async function logout() {
    const directory = defaultOptions.configDirectory;
    const configFilePath = `${directory}/auth.json`;
    if ((0, fs_1.existsSync)(configFilePath)) {
        (0, fs_1.unlinkSync)(configFilePath);
    }
}
exports.logout = logout;
async function loadCredentials() {
    const directory = defaultOptions.configDirectory;
    const configFilePath = `${directory}/auth.json`;
    if (!(0, fs_1.existsSync)(configFilePath)) {
        return;
    }
    return JSON.parse((0, fs_1.readFileSync)(configFilePath, 'utf8'));
}
exports.loadCredentials = loadCredentials;

const homedir = require('os').homedir();

const defaultOptions = {
    configDirectory: `${homedir}/.anypay`
}

import { existsSync, mkdirSync, unlinkSync, writeFileSync, readFileSync } from 'fs'

export async function saveAccountCredentials(json: any) {

    const directory = defaultOptions.configDirectory

    const configFilePath = `${directory}/auth.json`

    if (!existsSync(directory)) {

        mkdirSync(directory)

    }

    writeFileSync(configFilePath, JSON.stringify(json, null, 2))

    return json

}

export async function logout() {

    const directory = defaultOptions.configDirectory

    const configFilePath = `${directory}/auth.json`

    if (existsSync(configFilePath)) {

        unlinkSync(configFilePath)

    }

}

export async function loadCredentials() {

    const directory = defaultOptions.configDirectory

    const configFilePath = `${directory}/auth.json`

    if (!existsSync(configFilePath)) {
        return
    }

    return JSON.parse(readFileSync(configFilePath, 'utf8'))

}
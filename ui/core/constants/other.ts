export const CURRENT_PHASE = 5;

export const REPO_NAME = 'wowsim-rebuffed';

export const ENHANCEMENT_REACTION_TIME_MS = 250;

// Get 'elemental_shaman', the pathname part after the repo name
const pathnameParts = window.location.pathname.split('/');
const repoPartIdx = pathnameParts.findIndex(part => part == REPO_NAME);
export const SPEC_DIRECTORY = repoPartIdx == -1 ? '' : pathnameParts[repoPartIdx + 1];

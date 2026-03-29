import {fileURLToPath, URL} from 'node:url'

import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig(({command, mode, ssrBuild}) => {
	const ret = {
		plugins: [vue()],
		resolve: {
			alias: {
				'@': fileURLToPath(new URL('./src', import.meta.url))
			}
		},
		server: {
			proxy: {
				'/liveness': {
					target: 'http://localhost:3000',
					changeOrigin: true
				},
				'/me': {
					target: 'http://localhost:3000',
					changeOrigin: true
				},
				'/session': {
					target: 'http://localhost:3000',
					changeOrigin: true
				},
				'/storage': {
					target: 'http://localhost:3000',
					changeOrigin: true
				},
				'/users': {
					target: 'http://localhost:3000',
					changeOrigin: true
				}
			}
		}
	};
	ret.define = {
		"__API_URL__": JSON.stringify("http://localhost:3000"),
	};
	return ret;
})
